// internal/lab/breaker.go（节选）：错的那一版
func (b *NaiveBreaker) check() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.state == StateOpen {
		if time.Since(b.openedAt) < b.timeout {
			return false
		}
		b.state = StateHalfOpen
		b.probes = 0
	}
	if b.state == StateHalfOpen {
		b.probes++ // 只记账，不拒绝 —— 这就是 bug
	}
	return true
}
