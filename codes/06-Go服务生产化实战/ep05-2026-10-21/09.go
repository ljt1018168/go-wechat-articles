// 错：三个副本 = 三倍的量
go func() {
	t := time.NewTicker(200 * time.Millisecond)
	for range t.C {
		runDailyReport()
	}
}()
