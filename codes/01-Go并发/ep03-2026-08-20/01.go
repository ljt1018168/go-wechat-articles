// Go 1.23.3
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func demoParkedMemory() {
	const n = 200_000
	ch := make(chan struct{}) // 无缓冲
	var wg sync.WaitGroup
	wg.Add(n)

	var m0 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)

	start := time.Now()
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			<-ch // 阻塞，直到 main close
		}()
	}
	// 给调度器时间，让这 n 个 goroutine 真正 park 到 recvq 上
	time.Sleep(1 * time.Second)
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)

	allocDelta := float64(m1.Alloc-m0.Alloc) / 1024 / 1024
	sysDelta := float64(m1.Sys-m0.Sys) / 1024 / 1024
	fmt.Printf("[Demo1] 创建 %d 个被阻塞的 goroutine（close 前 NumGoroutine=%d）\n", n, runtime.NumGoroutine())
	fmt.Printf("[Demo1]   Alloc 增量 = %.1f MiB (%.0f B/个)\n", allocDelta, float64(m1.Alloc-m0.Alloc)/n)
	fmt.Printf("[Demo1]   Sys   增量 = %.1f MiB (%.0f B/个)\n", sysDelta, float64(m1.Sys-m0.Sys)/n)
	fmt.Printf("[Demo1]   创建+park 耗时 = %v\n", time.Since(start))

	t := time.Now()
	close(ch)
	wg.Wait()
	fmt.Printf("[Demo1]   close 后全部唤醒耗时 = %v (≈ %.0f 万次唤醒/秒)\n",
		time.Since(t), float64(n)/time.Since(t).Seconds()/1e4)
}
