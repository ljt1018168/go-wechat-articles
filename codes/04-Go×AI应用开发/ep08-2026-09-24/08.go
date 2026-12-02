func (m *Metrics) recordSuccess(p, c int) {
	atomic.AddInt64(&m.success, 1)
	atomic.AddInt64(&m.promptTokens, int64(p))
	atomic.AddInt64(&m.completionTokens, int64(c))
}

// 价格从配置读，千万别硬编码进代码
func (m *Metrics) costUSD(pricePrompt, priceCompletion float64) float64 {
	p := float64(atomic.LoadInt64(&m.promptTokens))
	c := float64(atomic.LoadInt64(&m.completionTokens))
	return p/1e6*pricePrompt + c/1e6*priceCompletion
}
