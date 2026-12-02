func startWorker() {
	go func() {
		t := time.NewTicker(10 * time.Millisecond)
		buf := make([]byte, 64<<10) // 64KB 缓冲区
		for range t.C {
			buf[0]++ // 这里换成你的业务逻辑
		}
	}()
}
