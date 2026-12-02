// cmd/e2retryhttp/main.go（节选）
const total = time.Second
const reserve = 100 * time.Millisecond // 留给降级/兜底
deadline := time.Now().Add(total)
ctx, cancel := context.WithTimeout(context.Background(), total)
defer cancel()

_, attempts, err := lab.Retry(ctx, policy, func(ctx context.Context, a int) (int, error) {
	left := 4 - a + 1
	remain := time.Until(deadline) - reserve
	if remain < 0 {
		remain = 0
	}
	per := remain / time.Duration(left+1) // +1 就是留给兜底的那一份
	actx, acancel := context.WithTimeout(ctx, per)
	defer acancel()
	return 0, call(actx)
})
