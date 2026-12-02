package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/metrics"
	"sort"
	"strconv"
	"sync"
	"time"
)

func schedLatency() (p50, p99, max float64, count uint64) {
	s := []metrics.Sample{{Name: "/sched/latencies:seconds"}}
	metrics.Read(s)
	h := s[0].Value.Float64Histogram()
	for _, c := range h.Counts { count += c }
	if count == 0 { return }
	pick := func(q float64) float64 {
		target := uint64(float64(count) * q)
		var acc uint64
		for i, c := range h.Counts {
			acc += c
			if acc >= target { return h.Buckets[i+1] }
		}
		return h.Buckets[len(h.Buckets)-1]
	}
	for i := len(h.Counts) - 1; i >= 0; i-- {
		if h.Counts[i] > 0 { max = h.Buckets[i+1]; break }
	}
	return pick(0.5), pick(0.99), max, count
}

func main() {
	factor := 1
	if len(os.Args) > 1 { factor, _ = strconv.Atoi(os.Args[1]) }
	yield := len(os.Args) > 2 && os.Args[2] == "yield"
	p := runtime.GOMAXPROCS(0)
	load := p * factor

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < load; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x := 0
			for {
				select {
				case <-stop: return
				default:
				}
				for j := 0; j < 300000; j++ { x++ }
				if x < 0 { fmt.Println(x) }
				if yield { runtime.Gosched() }
			}
		}()
	}

	const N = 1500
	delays := make([]time.Duration, 0, N)
	time.Sleep(100 * time.Millisecond)
	for i := 0; i < N; i++ {
		target := time.Now().Add(1 * time.Millisecond)
		time.Sleep(time.Until(target))
		delays = append(delays, time.Since(target))
	}
	close(stop); wg.Wait()

	sort.Slice(delays, func(i, j int) bool { return delays[i] < delays[j] })
	q := func(f float64) time.Duration {
		idx := int(float64(len(delays)-1) * f)
		return delays[idx].Round(time.Microsecond)
	}
	p50, p99, mx, cnt := schedLatency()

	mode := "不让出"
	if yield { mode = "每块后 Gosched" }
	fmt.Printf("GOMAXPROCS=%d  CPU密集goroutine=%d (%dx)  干扰源=%s\n", p, load, factor, mode)
	fmt.Printf("  应用层唤醒延迟   p50=%v  p90=%v  p99=%v  max=%v\n", q(0.5), q(0.9), q(0.99), q(1.0))
	fmt.Printf("  /sched/latencies p50=%.3fms p99=%.3fms max=%.3fms (采样数=%d)\n",
		p50*1000, p99*1000, mx*1000, cnt)
}
