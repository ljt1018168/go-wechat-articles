func demoCancel() int64 {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	var completed int64
	const workers = 8
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		if err := acquire(ctx, sem); err != nil { // 抢不到配额且 ctx 已取消 → 直接放弃
			fmt.Printf("  ctx 已取消，剩余任务不再启动: %v\n", err)
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			atomic.AddInt64(&completed, 1)
			time.Sleep(50 * time.Millisecond)
		}()
	}
	wg.Wait()
	return completed
}
