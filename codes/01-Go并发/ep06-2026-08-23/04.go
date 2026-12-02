for {
	select {
	case <-time.After(5 * time.Second): // 每次循环都 new 一个 timer
		doSomething()
	case <-quit:
		return
	}
}
