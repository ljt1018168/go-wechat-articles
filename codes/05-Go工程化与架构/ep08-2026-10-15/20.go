// internal/lab/breaker.go（节选）：对的那一版
func (b *SafeBreaker) acquire() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.state == StateOpen {
		if time.Since(b.openedAt) < b.timeout {
			return ErrOpen
		}
		b.setState(StateHalfOpen)
	}
	if b.state == StateHalfOpen {
		if b.probes >= b.halfOpenMax { // 配额在这里，别的都得排队
			return ErrTooManyProbes
		}
		b.probes++
		b.granted++
	}
	return nil
}
