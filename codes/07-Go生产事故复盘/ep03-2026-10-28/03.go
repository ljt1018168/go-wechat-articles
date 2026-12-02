package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"sync"
	"time"
)

//go:noinline
func grow(n int) byte {
	var pad [4096]byte
	pad[n%len(pad)] = byte(n)
	if n > 0 {
		pad[1] += grow(n - 1)
	}
	return pad[n%len(pad)]
}

func read(name string) uint64 {
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

func main() {
	runtime.GC()
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("baseline    : gc=%d stacks=%.1fMB\n",
		read("/gc/cycles/total:gc-cycles"), float64(read("/memory/classes/heap/stacks:bytes"))/(1<<20))

	keep := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 3000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = grow(64)
			<-keep
		}()
	}
	time.Sleep(1500 * time.Millisecond)
	fmt.Printf("after stacks: gc=%d stacks=%.1fMB\n",
		read("/gc/cycles/total:gc-cycles"), float64(read("/memory/classes/heap/stacks:bytes"))/(1<<20))
	close(keep)
	wg.Wait()
}
