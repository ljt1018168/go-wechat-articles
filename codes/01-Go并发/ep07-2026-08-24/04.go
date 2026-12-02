func demoPanic() int64 {
	var completed int64
	const workers = 8
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		i := i
		_ = acquire(context.Background(), sem)
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("  [recover] worker 捕获 panic: %v\n", r)
				}
			}()
			if i == 5 {
				panic("boom from task 5")
			}
			atomic.AddInt64(&completed, 1)
			time.Sleep(10 * time.Millisecond)
		}()
	}
	wg.Wait()
	return completed
}
