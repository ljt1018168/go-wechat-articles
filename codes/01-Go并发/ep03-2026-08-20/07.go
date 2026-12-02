// 错误：main 在 close 之前就阻塞在 range 上，而 close 永远不会执行到
func wrongCloseOrder() {
	ch := make(chan int)
	for v := range ch { // 永远等不到 close
		_ = v
	}
	close(ch) // 死代码
}
