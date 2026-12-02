// Go 最小 RAG 完整链路 demo（Go 1.23，go run 即可，零第三方依赖，无需 API key）
//
// 上半场（检索）复用 ep04 的「简化 Embedding + 余弦相似度」：
//   文本 -> 向量 -> TopK 召回。
// 下半场（生成）用一个本地 mock LLM（OpenAI 兼容的 /v1/chat/completions）
// 模拟「严格依据资料回答」的生成器。真实环境把 mock 换成 OpenAI / 通义 / 本地 vLLM 即可，
// retrieve -> 组装 Prompt -> 调用 -> 解析 的编排完全一致。
//
// 教学用简化 Embedding 不是真实语义模型，但能完整跑通「检索接进生成」链路。
package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"time"
	"unicode"
)

const Dim = 512

// ---------- 上半场：简化 Embedding + 余弦相似度（与 ep04 一致） ----------

func tokenize(text string) []string {
	text = strings.ToLower(text)
	runes := []rune(text)
	var tokens []string
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			tokens = append(tokens, "w:"+buf.String())
			buf.Reset()
		}
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case unicode.Is(unicode.Han, r):
			flush()
			tokens = append(tokens, "u:"+string(r))
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			buf.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	for i := 0; i+1 < len(runes); i++ {
		if unicode.Is(unicode.Han, runes[i]) && unicode.Is(unicode.Han, runes[i+1]) {
			tokens = append(tokens, "b:"+string(runes[i])+string(runes[i+1]))
		}
	}
	return tokens
}

func hashIdx(t string) int {
	h := fnv.New32a()
	h.Write([]byte(t))
	return int(h.Sum32()) % Dim
}

// embed 把文本映射成 L2 归一化的 Dim 维向量。idf 为 nil 时退化为纯 TF。
func embed(text string, idf map[string]float64) []float64 {
	tf := map[string]float64{}
	for _, t := range tokenize(text) {
		tf[t]++
	}
	vec := make([]float64, Dim)
	for t, c := range tf {
		w := c
		if idf != nil {
			w *= idf[t]
		}
		vec[hashIdx(t)] += w
	}
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}

// cosine：向量已 L2 归一化，点积即余弦相似度。
func cosine(a, b []float64) float64 {
	var dot float64
	for i := range a {
		dot += a[i] * b[i]
	}
	return dot
}

type doc struct {
	text string
	vec  []float64
}

type Index struct {
	docs []doc
	idf  map[string]float64
}

// NewIndex：先算 IDF 再向量化（带加权，召回更准）。
func NewIndex(corpus []string) *Index {
	df := map[string]int{}
	for _, c := range corpus {
		seen := map[string]bool{}
		for _, t := range tokenize(c) {
			if !seen[t] {
				df[t]++
				seen[t] = true
			}
		}
	}
	n := float64(len(corpus))
	idf := map[string]float64{}
	for t, d := range df {
		idf[t] = math.Log((n+1)/(float64(d)+1)) + 1
	}
	idx := &Index{idf: idf}
	for _, c := range corpus {
		idx.docs = append(idx.docs, doc{c, embed(c, idf)})
	}
	return idx
}

// NewTFIndex：不带 IDF 的纯 TF 索引（召回更容易错排，用来演示「检索错 -> 生成错」）。
func NewTFIndex(corpus []string) *Index {
	idx := &Index{idf: nil}
	for _, c := range corpus {
		idx.docs = append(idx.docs, doc{c, embed(c, nil)})
	}
	return idx
}

type hit struct {
	text  string
	score float64
}

func (ix *Index) Query(q string, topK int) []hit {
	qv := embed(q, ix.idf)
	hits := make([]hit, 0, len(ix.docs))
	for _, d := range ix.docs {
		hits = append(hits, hit{d.text, cosine(qv, d.vec)})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	if topK > len(hits) {
		topK = len(hits)
	}
	return hits[:topK]
}

// ---------- 下半场：mock LLM（OpenAI 兼容，本地模拟「依据资料回答」） ----------

type chatReq struct {
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

type chatResp struct {
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// splitUser 从 user 消息里拆出「问题」和「<context> 资料块」。
func splitUser(content string) (q, ctx string) {
	if i := strings.Index(content, "<context>"); i >= 0 {
		q = strings.TrimSpace(strings.TrimPrefix(content[:i], "问题："))
		rest := content[i+len("<context>"):]
		if j := strings.Index(rest, "</context>"); j >= 0 {
			ctx = strings.TrimSpace(rest[:j])
		} else {
			ctx = strings.TrimSpace(rest)
		}
		return q, ctx
	}
	return strings.TrimSpace(content), ""
}

// parseCtx 把资料块按 [n] 行解析成 map。
func parseCtx(ctx string) (map[int]string, []int) {
	chunks := map[int]string{}
	var order []int
	cur := -1
	for _, line := range strings.Split(ctx, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			end := strings.Index(line, "]")
			if end > 1 {
				var num int
				fmt.Sscanf(line[1:end], "%d", &num)
				if num > 0 {
					cur = num
					chunks[num] = strings.TrimSpace(line[end+1:])
					order = append(order, num)
					continue
				}
			}
		}
		if cur > 0 {
			chunks[cur] += " " + line
		}
	}
	return chunks, order
}

// generate：模拟一个「严格依据资料」的 RAG 生成器。
// 没有资料就拒绝回答；有资料就挑和提问重叠最高的那段作为依据。
func generate(q, ctx string) string {
	if ctx == "" {
		return "（我无法回答）资料里没有相关内容，这个问题我答不了。"
	}
	chunks, order := parseCtx(ctx)
	if len(order) == 0 {
		return "（我无法回答）资料为空。"
	}
	qt := map[string]bool{}
	for _, t := range tokenize(q) {
		qt[t] = true
	}
	bestN, bestScore := order[0], -1
	for _, n := range order {
		s := 0
		for _, t := range tokenize(chunks[n]) {
			if qt[t] {
				s++
			}
		}
		if s > bestScore {
			bestScore, bestN = s, n
		}
	}
	return fmt.Sprintf("针对你的问题「%s」，我依据资料[%d]：%s。结论：按该资料处理即可。",
		q, bestN, chunks[bestN])
}

func mockLLM() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req chatReq
		_ = json.Unmarshal(b, &req)
		q, ctx := "", ""
		for _, m := range req.Messages {
			if m.Role == "user" {
				q, ctx = splitUser(m.Content)
			}
		}
		resp := chatResp{}
		resp.Choices = append(resp.Choices, struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
		}{})
		resp.Choices[0].Message.Role = "assistant"
		resp.Choices[0].Message.Content = generate(q, ctx)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
}

const systemPrompt = "你是一个严谨的 Go 技术助手。只依据下面<context>里的资料回答；" +
	"如果资料里没有相关信息，明确说「资料里没有提到」，不要编造。回答时标注引用的资料编号。"

// assemblePrompt 把 TopK 召回拼成带 grounding 指令的 Prompt。
func assemblePrompt(q string, hits []hit) string {
	var sb strings.Builder
	sb.WriteString("问题：" + q + "\n\n<context>\n")
	for i, h := range hits {
		sb.WriteString(fmt.Sprintf("[%d] %s\n", i+1, h.text))
	}
	sb.WriteString("</context>")
	return sb.String()
}

// callLLM 组装 messages 并调用（mock）大模型，返回 (答案, 完整 Prompt)。
func callLLM(srv *httptest.Server, q string, hits []hit) (string, string) {
	prompt := assemblePrompt(q, hits)
	reqBody, _ := json.Marshal(map[string]any{
		"model": "mock-rag-llm",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": prompt},
		},
	})
	resp, err := http.Post(srv.URL+"/v1/chat/completions", "application/json", strings.NewReader(string(reqBody)))
	if err != nil {
		return "ERR:" + err.Error(), prompt
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var cr chatResp
	_ = json.Unmarshal(b, &cr)
	if len(cr.Choices) == 0 {
		return "ERR:empty", prompt
	}
	return cr.Choices[0].Message.Content, prompt
}

// rerank：用 query 与文档的「联合打分」（这里用关键词重叠近似 cross-encoder）重排。
func rerank(q string, hits []hit) []hit {
	qt := map[string]bool{}
	for _, t := range tokenize(q) {
		qt[t] = true
	}
	out := make([]hit, len(hits))
	copy(out, hits)
	for i := range out {
		s := 0
		for _, t := range tokenize(out[i].text) {
			if qt[t] {
				s++
			}
		}
		out[i].score = float64(s) // 重排分数（越相关越高）
	}
	sort.Slice(out, func(i, j int) bool { return out[i].score > out[j].score })
	return out
}

// ---------- 主流程 ----------

func main() {
	corpus := []string{
		"Go 的 goroutine 泄漏通常发生在忘记关闭 channel 或者没消费完的时候",
		"Go 的 channel 用于 goroutine 之间安全地传递数据",
		"Go 的 context 用来在 goroutine 之间传递取消信号和超时控制",
		"Go benchmark 用 testing 包的 Benchmark 函数测量 ns/op",
		"Go 的 sync.Pool 可以复用临时对象从而减少 GC 压力",
		"Go 的 GMP 调度模型决定了 goroutine 如何映射到操作系统线程",
		"Go 的 http server 默认没有超时，生产环境需要手动设置",
		"Go 的 pprof 可以用来做 CPU 和内存的性能分析",
		"文本 embedding 模型可以把一句话变成高维向量，用于语义检索",
		"向量数据库如 Milvus 和 Qdrant 专门存储和检索高维向量",
		"余弦相似度衡量两个向量方向的接近程度，常用于文本匹配",
		"RAG 把检索到的文档喂给大模型，让它基于资料回答而不是凭空生成",
	}

	q := "goroutine 泄漏怎么排查"
	idfIdx := NewIndex(corpus)
	tfIdx := NewTFIndex(corpus)
	srv := mockLLM()
	defer srv.Close()

	fmt.Println("================ 实验一：检索正确 + 生成（IDF 索引） ================")
	top := idfIdx.Query(q, 3)
	fmt.Println("检索 Top3（score）：")
	for i, h := range top {
		fmt.Printf("  [%d] %.4f  %s\n", i+1, h.score, h.text)
	}
	answer, prompt := callLLM(srv, q, top)
	fmt.Println("\n--- 喂给大模型的 Prompt（节选）---")
	fmt.Println(truncate(prompt, 320))
	fmt.Println("\n--- 大模型回答 ---")
	fmt.Println(answer)

	fmt.Println("\n================ 实验二：不做检索，直接问 ================")
	noCtxAnswer, _ := callLLM(srv, q, nil)
	fmt.Println("检索为空时，大模型的回答：")
	fmt.Println(noCtxAnswer)
	fmt.Println("（注：真实大模型若没加 grounding 指令，会直接凭记忆编一个看似合理的答案——这正是 RAG 要防的幻觉）")

	fmt.Println("\n================ 实验三：检索错了 -> 生成跟着错（纯 TF 索引） ================")
	tfTop1 := tfIdx.Query(q, 1)
	fmt.Printf("纯 TF 索引召回的 Top1（错误资料）：%.4f  %s\n", tfTop1[0].score, tfTop1[0].text)
	wrongAnswer, _ := callLLM(srv, q, tfTop1)
	fmt.Println("大模型基于这条错误资料给出的回答：")
	fmt.Println(wrongAnswer)
	fmt.Println("-> 资料错了，模型再「严谨」也只能在错资料上硬编。这就是「检索是瓶颈」的现场。")

	fmt.Println("\n================ 实验四：重排（rerank）把真相关的 chunk 顶到第一位 ================")
	recalled := tfIdx.Query(q, len(corpus))
	fmt.Println("重排前 Top3：")
	for i := 0; i < 3; i++ {
		fmt.Printf("  [%d] %s\n", i+1, recalled[i].text)
	}
	rk := rerank(q, recalled)
	fmt.Println("重排后 Top3：")
	for i := 0; i < 3; i++ {
		fmt.Printf("  [%d] %s\n", i+1, rk[i].text)
	}

	fmt.Println("\n================ 实验五：检索延迟 benchmark（512 维，Apple M4） ================")
	benchRetrieval()

	fmt.Println("\n================ 上下文预算：TopK 越大，塞进 Prompt 越多 ================")
	for _, k := range []int{3, 5, 10} {
		h := idfIdx.Query(q, k)
		p := assemblePrompt(q, h)
		fmt.Printf("TopK=%d  组装后 Prompt 长度=%d 字符（约 %d token，中文约 1.5 token/字）\n",
			k, len([]rune(p)), len([]rune(p))*3/2)
	}
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + " ...(略)"
}

// benchRetrieval：在不同语料规模下分别测量「建库（一次性离线）」和「单次 Query（每次请求）」延迟（真实运行）。
func benchRetrieval() {
	topics := []string{"goroutine", "channel", "context", "sync.Pool", "GMP",
		"http server", "pprof", "embedding", "向量数据库", "RAG", "benchmark", "GC"}
	makeCorpus := func(n int) []string {
		c := make([]string, n)
		for i := 0; i < n; i++ {
			c[i] = fmt.Sprintf("Go 技术文档片段 编号 %d 关于 %s 的一些说明与注意事项", i, topics[i%len(topics)])
		}
		return c
	}
	for _, n := range []int{10_000, 50_000, 100_000, 500_000} {
		corpus := makeCorpus(n)
		t0 := time.Now()
		ix := NewTFIndex(corpus) // 建库：离线一次性成本
		build := time.Since(t0)
		t1 := time.Now()
		_ = ix.Query("goroutine 泄漏怎么排查", 3)
		q1 := time.Since(t1)
		_ = ix
		fmt.Printf("N=%d  建库=%v  单次 Query=%v\n", n, build, q1)
	}
}
