func (c *Client) backoff(attempt int) time.Duration {
	base := float64(c.baseDelay)
	d := base * math.Pow(2, float64(attempt-1)) // 指数：150ms, 300ms, 600ms...
	if d > float64(c.maxDelay) {
		d = float64(c.maxDelay) // 封顶，别退到天荒地老
	}
	d = d * c.rng.Float64() // full jitter：[0, d)
	if d < 1 {
		d = 1
	}
	return time.Duration(d)
}
