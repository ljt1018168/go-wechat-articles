package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"sync"
	"time"
)

func main() {
	runtime.GOMAXPROCS(4)

	const N = 100
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x := 0
			for {
				select {
				case <-stop:
					return
				default:
				}
				for j := 0; j < 100000; j++ {
					x++
				}
			}
		}()
	}

	s := []metrics.Sample{{Name: "/sched/gomaxprocs:threads"}}
	metrics.Read(s)
	fmt.Printf("P 数=%d  goroutine 数=%d\n", s[0].Value.Uint64(), runtime.NumGoroutine())
	time.Sleep(1500 * time.Millisecond)
	close(stop)
	wg.Wait()
}
