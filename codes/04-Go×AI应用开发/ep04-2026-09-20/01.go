// Go 最小向量检索 demo（Go 1.23，go run 即可，无需 API key）
//
// 教学用「简化 embedding」：基于 n-gram hashing + TF-IDF，把文本变成定长向量。
// 它是确定性的、可离线运行，让整条「文本 -> 向量 -> 检索」链路能本地跑通。
// 生产环境请换成真实 embedding 模型（OpenAI text-embedding-3-small / bge-m3 等），
// 存储与检索请换成 pgvector / Milvus / Qdrant，并上 ANN 索引。
package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
	"unicode"
)

const Dim = 512

// tokenize：英文/数字按「词」、汉字按「单字 uni-gram + 相邻 bi-gram」切分。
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
	// 汉字 bi-gram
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

// embed：把文本映射成 L2 归一化的 Dim 维向量。
// idf 非空时做 TF-IDF 加权；idf 为 nil 时退化为纯 TF。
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

// NewIndex：先统计文档频率 DF，再算 IDF，最后把每篇文档向量化。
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
		idx.docs = append(idx.docs, doc{text: c, vec: embed(c, idf)})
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
	fmt.Println("Query:", q)
	fmt.Println("--- 无 IDF（纯 TF）的召回，看错排 ---")
	tfIdx := &Index{docs: nil, idf: nil}
	for _, c := range corpus {
		tfIdx.docs = append(tfIdx.docs, doc{c, embed(c, nil)})
	}
	for i, h := range tfIdx.Query(q, 3) {
		fmt.Printf("  Top%d  score=%.4f  %s\n", i+1, h.score, h.text)
	}

	fmt.Println("--- 加 IDF 加权后的召回 ---")
	ix := NewIndex(corpus)
	for i, h := range ix.Query(q, 3) {
		fmt.Printf("  Top%d  score=%.4f  %s\n", i+1, h.score, h.text)
	}

	fmt.Println()
	rng := rand.New(rand.NewSource(42))
	for _, n := range []int{10_000, 50_000, 100_000, 500_000} {
		vecs := make([][]float64, n)
		for i := 0; i < n; i++ {
			v := make([]float64, Dim)
			var norm float64
			for j := 0; j < Dim; j++ {
				v[j] = rng.NormFloat64()
				norm += v[j] * v[j]
			}
			inv := 1 / math.Sqrt(norm)
			for j := 0; j < Dim; j++ {
				v[j] *= inv
			}
			vecs[i] = v
		}
		qv := make([]float64, Dim)
		var qn float64
		for j := 0; j < Dim; j++ {
			qv[j] = rng.NormFloat64()
			qn += qv[j] * qv[j]
		}
		inv := 1 / math.Sqrt(qn)
		for j := 0; j < Dim; j++ {
			qv[j] *= inv
		}
		start := time.Now()
		var dummy float64
		for _, v := range vecs {
			dummy += cosine(qv, v)
		}
		fmt.Printf("暴力扫描 N=%d 条向量, 单次 Query 耗时=%v\n", n, time.Since(start))
		_ = dummy
	}
}
