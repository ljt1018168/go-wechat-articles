func blockedWorker(ctx context.Context) {
	go func() {
		select {
		case <-ctx.Done():
			return
		}
	}()
}

func demoLeak() {
	time.Sleep(50 * time.Millisecond)
	base := runtime.NumGoroutine()

	// 正例：每次 cancel()
	for i := 0; i < 200; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		blockedWorker(ctx)
		cancel()
	}
	time.Sleep(80 * time.Millisecond)
	cleaned := runtime.NumGoroutine()
	fmt.Printf("每次 cancel(): goroutine %d -> %d (回到基线)\n", base, cleaned)

	// 反例：WithCancel 后从不 cancel（go vet 会在这里报警）
	for i := 0; i < 200; i++ {
		ctx, _ := context.WithCancel(context.Background()) // 故意丢弃 cancel
		blockedWorker(ctx)
	}
	time.Sleep(80 * time.Millisecond)
	leaked := runtime.NumGoroutine()
	fmt.Printf("从不 cancel:  goroutine %d -> %d (泄漏 +%d)\n", base, leaked, leaked-base)
}
