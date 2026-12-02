type RateLimiter struct {
	mu        sync.Mutex
	tokens    float64
	max       float64
	refillPer time.Duration // 补充 1 个 token 需要的时间
	last      time.Time
}

func NewRateLimiter(rps int) *RateLimiter {
	return &RateLimiter{
		tokens:    float64(rps),
		max:       float64(rps),
		refillPer: time.Second / time.Duration(rps),
		last:      time.Now(),
	}
}

func (l *RateLimiter) Wait(ctx context.Context) error {
	for {
		l.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(l.last)
		l.tokens += elapsed.Seconds() / l.refillPer.Seconds() // 按时间补充令牌
		if l.tokens > l.max {
			l.tokens = l.max
		}
		l.last = now
		if l.tokens >= 1 {
			l.tokens -= 1
			l.mu.Unlock()
			return nil
		}
		wait := time.Duration((1 - l.tokens) * float64(l.refillPer))
		l.mu.Unlock()
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
