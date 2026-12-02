// cmd/resilience/main.go（骨架，构件都来自上面的 lab 包）
func (c *Client) Get(ctx context.Context, key string) (Result, error) {
	// 1. 入口过载保护：并发满了立刻拒绝，绝不排队
	err := c.gate.Run(ctx, func(ctx context.Context) error {
		// 2. 熔断：确定不可用就别打了，重试在熔断里面，它制造的流量同样受熔断保护
		return c.breaker.Do(func() error {
			// 3. 重试：次数少、带抖动、按错误分类
			_, attempts, rerr := lab.Retry(ctx, lab.Policy{
				MaxAttempts: 2,
				Base:        50 * time.Millisecond,
				Max:         200 * time.Millisecond,
				Jitter:      lab.JitterFull,
				Retryable:   lab.RetryableHTTP,
			}, func(ctx context.Context, attempt int) (Result, error) {
				// 4. 单次尝试的超时从剩余预算里切
				per := remaining(ctx) / time.Duration(3-attempt)
				actx, cancel := context.WithTimeout(ctx, per)
				defer cancel()
				return c.doOnce(actx, key)
			})
			c.metrics.ObserveAttempts(attempts)
			return rerr
		})
	})
	// 5. 最外层兜底：无论是被拒绝、被熔断还是真失败，都给调用方一个能用的结果
	if err != nil {
		c.metrics.IncDegraded(reason(err))
		return c.fallback(key), nil
	}
	...
}
