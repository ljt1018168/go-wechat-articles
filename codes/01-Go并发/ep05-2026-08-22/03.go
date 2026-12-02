func demoCancelTree() {
	root, cancel := context.WithCancel(context.Background())
	children := make([]context.Context, 5)
	for i := range children {
		children[i], _ = context.WithCancel(root)
	}
	cancel() // 同步广播给 5 个直接子
	allDone := true
	for i, c := range children {
		select {
		case <-c.Done():
		default:
			allDone = false
			fmt.Printf("  child %d 未收到取消\n", i)
		}
	}
	fmt.Printf("父 ctx 取消后，5 个直接子 ctx 全部收到 Done 信号: %v\n", allDone)
}
