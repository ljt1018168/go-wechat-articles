package main

import (
	"fmt"
	"runtime"
	"sync"
)

// 创建 n 个"空闲"goroutine（阻塞在 channel 上），
// 分别看 Alloc（Go 堆，主要是 g 结构体）和 Sys（来自 OS，主要是栈）。
func main() {
	const n = 100_000

	var m0 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)

	block := make(chan struct{}) // 永不关闭，让 goroutine 一直阻塞、栈保持分配
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			wg.Done()
			<-block // 阻塞，直到程序退出
		}()
	}
	wg.Wait() // 等所有 goroutine 真正被创建出来

	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)

	alloc := int64(m1.Alloc) - int64(m0.Alloc)
	sys := int64(m1.Sys) - int64(m0.Sys)
	per := float64(alloc+sys) / float64(n)
	_ = alloc
	_ = sys
	fmt.Printf("goroutine 数=%d  真实单占用=%.0f B (%.2f KiB)\n", n, per, per/1024)
}
