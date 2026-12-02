// Go 1.23.3
func fanIn(srcA, srcB <-chan string) {
	a, b := srcA, srcB
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil // 关键：置 nil 后这个 case 再也不会被选中
				continue
			}
			fmt.Println("from A:", v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			fmt.Println("from B:", v)
		}
	}
}
