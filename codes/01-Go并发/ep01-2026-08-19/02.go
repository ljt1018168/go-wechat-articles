func preemption() {
	runtime.GOMAXPROCS(1)
	go func() {
		for {
			// 没有任何函数调用、不主动让出 CPU 的死循环
		}
	}()
	time.Sleep(50 * time.Millisecond)
	fmt.Println("preemption OK: 死循环占着 P，main 仍被调度到了")
}
