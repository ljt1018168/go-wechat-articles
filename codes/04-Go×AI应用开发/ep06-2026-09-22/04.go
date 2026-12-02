// ---------------- 极简 TF-IDF 向量检索（RAG 上半场 ep04 同款思路） ----------------

type hit struct {
	text  string
	score float64
}

var corpus = []struct {
	id   string
	text string
}{
	{"goleak", "goroutine 泄漏：开了 goroutine 却没退出通道，导致协程永远阻塞。排查方法是在启动时用 runtime.NumGoroutine 打点，或者接 go.uber.org/goleak 在测试里检测。"},
	{"chan", "channel 是 Go 的 CSP 并发原语，本身不是消息队列。无缓冲 channel 的发送和接收必须同时就绪，否则阻塞；缓冲 channel 满了也会阻塞发送。"},
	{"ctx", "context 用来在 API 边界之间传递取消信号、超时和请求作用域的值。net/http 的请求在客户端断开或 ServeHTTP 返回时会自动取消 r.Context()。"},
	{"mutex", "sync.Mutex 保护临界区；相比 channel，它更适合保护一小段共享状态。读写频繁时用 sync.RWMutex 能降低锁竞争。"},
	{"gc", "Go 的 GC 是并发三色标记清除，默认 GOGC=100。大对象频繁分配会触发更频繁的 GC，可用 sync.Pool 复用临时对象降低分配压力。"},
}

// tokenize 是一个简化的分词：英文/数字按词，CJK 按字。仅用于演示，生产请上 jieba/分词服务。
func tokenize(s string) map[string]int {
	counts := map[string]int{}
	runes := []rune(strings.ToLower(s))
	i := 0
	for i < len(runes) {
		r := runes[i]
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			j := i
			for j < len(runes) && ((runes[j] >= 'a' && runes[j] <= 'z') || (runes[j] >= '0' && runes[j] <= '9')) {
				j++
			}
			counts[string(runes[i:j])]++
			i = j
		} else if r >= 0x4e00 && r <= 0x9fff { // CJK 统一表意文字
			counts[string(r)]++
			i++
		} else {
			i++
		}
	}
	return counts
}

func search(query string, topK int) []hit {
	docs := make([]map[string]int, len(corpus))
	for i, c := range corpus {
		docs[i] = tokenize(c.text)
	}
	df := map[string]int{}
	for _, d := range docs {
		for t := range d {
			df[t]++
		}
	}
	N := float64(len(docs))
	idf := func(t string) float64 {
		if df[t] == 0 {
			return 0 // 语料里没有的词，对检索无贡献
		}
		return math.Log(N / float64(df[t]))
	}
	q := tokenize(query)
	qvec := map[string]float64{}
	for t, c := range q {
		qvec[t] = float64(c) * idf(t)
	}
	hits := make([]hit, 0, len(corpus))
	for i, d := range docs {
		dvec := map[string]float64{}
		for t, c := range d {
			dvec[t] = float64(c) * idf(t)
		}
		hits = append(hits, hit{text: corpus[i].text, score: cosine(qvec, dvec)})
	}
	sort.Slice(hits, func(a, b int) bool { return hits[a].score > hits[b].score })
	if topK > len(hits) {
		topK = len(hits)
	}
	return hits[:topK]
}

func cosine(a, b map[string]float64) float64 {
	var dot, na, nb float64
	for t, v := range a {
		dot += v * b[t]
		na += v * v
	}
	for _, v := range b {
		nb += v * v
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// ---------------- main ----------------

func main() {
	if os.Getenv("MCP_MODE") == "server" || (len(os.Args) > 1 && os.Args[1] == "--server") {
		serve()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--client" {
		client()
		return
	}
	fmt.Fprintln(os.Stderr, "usage:\n  MCP_MODE=server go run main.go   （server 模式）\n  go run main.go --client          （client 模式，会自动拉起 server）")
}
