package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
)

func main() {
	for _, n := range []int{1, 2, 4, 8} {
		runtime.GOMAXPROCS(n)
		s := []metrics.Sample{{Name: "/sched/gomaxprocs:threads"}}
		metrics.Read(s)
		fmt.Printf("GOMAXPROCS=%d  metrics=%d  NumCPU=%d\n",
			n, s[0].Value.Uint64(), runtime.NumCPU())
	}
}
