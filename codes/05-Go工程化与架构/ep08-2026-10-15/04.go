// internal/lab/retry.go（节选）
// Project 每成功一个请求存入 ratio 个 token，每次重试消耗 1 个。
// ratio=0.1 的直觉是"重试流量不超过正常流量的 10%"。
func (b *Budget) Deposit() {
	b.mu.Lock()
	b.tokens += b.ratio
	if b.tokens > b.max {
		b.tokens = b.max
	}
	b.mu.Unlock()
}

func (b *Budget) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens >= 1 {
		b.tokens--
		b.allow++
		return true
	}
	b.deny++
	return false
}
