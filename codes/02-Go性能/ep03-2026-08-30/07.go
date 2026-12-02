package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
)

const (
	blockSize = 64 * 1024 // 每块 64KB
	blocks    = 2000      // 一共 2000 块 = 128MB
)

// cache 模拟没有淘汰策略的本地缓存：所有对象都被全局变量引用，GC 收不掉。
var cache [][]byte

func modeCache() {
	cache = make([][]byte, 0, blocks)
	for i := 0; i < blocks; i++ {
		b := make([]byte, blockSize)
		b[0] = byte(i)
		cache = append(cache, b)
	}
}

// sinkBuf 只为了让分配「逃逸」到堆上。
// 否则逃逸分析会发现 b 出不了函数，直接栈上分配，这个实验就白做了。
var sinkBuf []byte

// churn 模拟高频分配后立刻丢弃：总字节数和 modeCache 一样，但没人引用。
func modeChurn() {
	for i := 0; i < blocks; i++ {
		b := make([]byte, blockSize)
		b[0] = byte(i)
		sinkBuf = b // 只保留最后一块，前面 1999 块全是垃圾
	}
	fmt.Fprintln(os.Stderr, "churn last block:", len(sinkBuf))
}

func main() {
	mode := flag.String("mode", "churn", "cache | churn")
	out := flag.String("out", "mem.prof", "heap profile 输出路径")
	flag.Parse()

	switch *mode {
	case "cache":
		modeCache()
	case "churn":
		modeChurn()
	default:
		fmt.Fprintln(os.Stderr, "unknown mode")
		os.Exit(1)
	}

	f, err := os.Create(*out)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// 必须先 GC。heap profile 报的是「最近一次完成的 GC」时的状态，
	// 不手动 GC 一下，最后这段的分配和释放都不算进去。
	runtime.GC()
	if err := pprof.Lookup("heap").WriteTo(f, 0); err != nil {
		panic(err)
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Printf("mode=%s TotalAlloc=%dMB HeapAlloc=%dMB NumGC=%d\n",
		*mode, ms.TotalAlloc>>20, ms.HeapAlloc>>20, ms.NumGC)
}
