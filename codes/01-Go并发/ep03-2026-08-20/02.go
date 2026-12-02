// Go 1.23.3
func demoBlockingShapes() {
	// 2a 无缓冲：send 必须等 receive 就位（会合）
	ub := make(chan int)
	go func() { ub <- 1 }() // 这个 send 会阻塞，直到下面收到
	fmt.Println("[Demo2a] 无缓冲收到:", <-ub)

	// 2b 有缓冲：满了才阻塞 send；空了才阻塞 receive
	buf := make(chan int, 1)
	buf <- 1
	fmt.Println("[Demo2b] 缓冲先收1:", <-buf)
	go func() { buf <- 2 }()
	fmt.Println("[Demo2b] 缓冲再收2:", <-buf)

	// 2c 从已关闭的 channel 接收：立即返回零值，不阻塞
	closed := make(chan int)
	close(closed)
	v, ok := <-closed
	fmt.Printf("[Demo2c] 关闭后接收: v=%d ok=%v （立即返回，不阻塞）\n", v, ok)

	// 2d 通过 select 证明：nil channel 的分支永远不会被选中 -> 永远阻塞
	var nilCh chan int
	select {
	case nilCh <- 1:
		fmt.Println("[Demo2d] nil channel 可发送")
	case x := <-nilCh:
		fmt.Println("[Demo2d] nil channel 可接收", x)
	default:
		fmt.Println("[Demo2d] nil channel 两个分支都被跳过 -> 走到 default（说明它永远阻塞）")
	}
}

func demoNonBlocking() {
	ch := make(chan int, 1)
	ch <- 1 // 占满缓冲
	select {
	case ch <- 2:
		fmt.Println("[Demo4] 发送成功")
	default:
		fmt.Println("[Demo4] 缓冲已满，default 立即执行，没有阻塞")
	}
}
