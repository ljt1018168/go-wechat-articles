baseline := runtime.NumGoroutine()
// ... 跑一波请求 ...
if cur := runtime.NumGoroutine(); cur > baseline*2 {
	log.Printf("WARNING: goroutine 数从 %d 涨到 %d", baseline, cur)
}
