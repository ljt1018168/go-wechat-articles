// 反例（每个循环都新建 Timer，泄漏）
for {
	select {
	case msg := <-ch:
		process(msg)
	case <-time.After(time.Second):
		return
	}
}

// 正例（复用 Timer）
timer := time.NewTimer(time.Second)
defer timer.Stop()
for {
	select {
	case msg := <-ch:
		process(msg)
		timer.Reset(time.Second)
	case <-timer.C:
		return
	}
}
