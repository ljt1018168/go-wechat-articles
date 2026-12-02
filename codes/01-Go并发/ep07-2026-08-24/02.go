func demoResource() (unboundedPeak, poolPeak int64) {
	const tasks = 1000
	const workers = 8

	// 无限制：每个任务直接 go func()
	var ubInflight, ubPeak int64
	var wg sync.WaitGroup
	for i := 0; i < tasks; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			done := enter(&ubInflight, &ubPeak)
			defer done()
			time.Sleep(time.Millisecond)
		}()
	}
	wg.Wait()
	unboundedPeak = ubPeak

	// 限制：最多 8 个并发
	var pInflight, pPeak int64
	sem := make(chan struct{}, workers)
	var wg2 sync.WaitGroup
	for i := 0; i < tasks; i++ {
		_ = acquire(context.Background(), sem)
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			defer func() { <-sem }()
			done := enter(&pInflight, &pPeak)
			defer done()
			time.Sleep(time.Millisecond)
		}()
	}
	wg2.Wait()
	poolPeak = pPeak
	return
}
