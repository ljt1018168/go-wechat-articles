// Go 1.23.3
package main

import "fmt"

func main() {
	const N = 1_000_000
	a := make(chan int, 1)
	b := make(chan int, 1)
	ca, cb := 0, 0
	for i := 0; i < N; i++ {
		// 两个都填满，保证这次 select 两个 case 都就绪
		a <- 1
		b <- 1
		select {
		case <-a:
			ca++
		case <-b:
			cb++
		}
		// 抽干"没被选中的那个"，下次才能继续两个都就绪
		select {
		case <-a:
		case <-b:
		default:
		}
	}
	fmt.Printf("a 被选中: %d (%.2f%%)\n", ca, 100*float64(ca)/N)
	fmt.Printf("b 被选中: %d (%.2f%%)\n", cb, 100*float64(cb)/N)
}
