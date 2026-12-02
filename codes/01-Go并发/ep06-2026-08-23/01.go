// Go 1.23.3
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// 泄漏 1：往没有接收方的无缓冲 channel 发数据
func leakSend(n int) {
	ch := make(chan int) // 无缓冲，全程无接收方
	for i := 0; i < n; i++ {
		go func() {
			ch <- 1 // 永远阻塞：没人收
		}()
	}
}

// 泄漏 2：context 建了不 cancel，子 goroutine 永远等 Done()
func leakContext() {
	ctx, cancel := context.WithCancel(context.Background())
	_ = ctx
	go func() {
		<-ctx.Done() // 永不触发
	}()
	_ = cancel // 故意不调用
}

// 泄漏 3：select 无 default 且 case 永不就绪
func leakSelect() {
	ch := make(chan int)
	go func() {
		select {
		case <-ch: // 没人发
		}
	}()
}

func main() {
	base := runtime.NumGoroutine()
	fmt.Printf("[基线] goroutine 数: %d\n", base)

	leakSend(50000)
	leakContext()
	leakSelect()
	time.Sleep(300 * time.Millisecond)

	after := runtime.NumGoroutine()
	fmt.Printf("[泄漏] goroutine 数: %d（新增 %d）\n", after, after-base)
}
