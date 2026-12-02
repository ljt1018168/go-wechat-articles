func callService(ctx context.Context, name string, d time.Duration, fail, ignore bool) error {
	if ignore {
		// 生产里最常见的取消失效根因：goroutine 没在看 ctx
		time.Sleep(d)
		fmt.Printf("[ok]     %s 完成（没读 ctx.Done()，取消信号无效）\n", name)
		return nil
	}
	// ... 正常 select 逻辑
}
