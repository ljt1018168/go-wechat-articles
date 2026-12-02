// go version go1.23.3 darwin/arm64
// 运行：GODEBUG=gctrace=1 GOGC=100 go run main.go
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"
)

// 模拟"常驻缓存 + 每轮临时分配"的服务负载。
func main() {
	const liveMB, churnMB, iters = 48, 48, 30

	// 常驻 48MB（模拟缓存/连接池），并持续读它以保证 GC 认定其存活
	live := make([]byte, liveMB<<20)
	for i := range live {
		live[i] = byte(i % 251)
	}

	var peak uint64
	done := make(chan struct{})
	go func() {
		var ms runtime.MemStats
		t := time.NewTicker(500 * time.Microsecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				runtime.ReadMemStats(&ms)
				for { // CAS 更新峰值，避免锁
					p := atomic.LoadUint64(&peak)
					if ms.HeapAlloc <= p {
						break
					}
					if atomic.CompareAndSwapUint64(&peak, p, ms.HeapAlloc) {
						break
					}
				}
			}
		}
	}()

	start := time.Now()
	var sink int
	for i := 0; i < iters; i++ {
		sink += int(live[(i*977)%len(live)]) // 持续读 live，保持存活
		for k := 0; k < churnMB; k++ {
			tmp := make([]byte, 1<<20) // 每轮 48MB 临时对象
			sink += int(tmp[0]) + len(tmp)
		}
	}
	_ = sink
	close(done)

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("NumGC=%d peak=%dMB wall=%dms\n", m.NumGC, atomic.LoadUint64(&peak)>>20, time.Since(start).Milliseconds())
	runtime.KeepAlive(live) // 关键：确保 live 在整个循环期间都被判定为存活
}
