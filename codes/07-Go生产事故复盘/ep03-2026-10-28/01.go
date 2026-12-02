package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
)

// 关心的内存类别，全部来自 runtime/metrics
var classes = []string{
	"/memory/classes/heap/objects:bytes",   // 堆上存活（+未清扫）对象
	"/memory/classes/heap/stacks:bytes",    // goroutine 栈（预留）
	"/memory/classes/heap/free:bytes",      // 空闲但还占着物理内存
	"/memory/classes/heap/released:bytes",  // 空闲且已归还系统
	"/memory/classes/heap/unused:bytes",    // 为对象预留但没用的 span 空间
	"/memory/classes/metadata/mcache/inuse:bytes",
	"/memory/classes/metadata/mspan/inuse:bytes",
	"/memory/classes/metadata/other:bytes",
	"/memory/classes/total:bytes",          // 上面这些的和（不含 cgo/syscall）
}

func snapshot() map[string]uint64 {
	s := make([]metrics.Sample, len(classes))
	for i, c := range classes {
		s[i].Name = c
	}
	metrics.Read(s)
	out := make(map[string]uint64, len(s))
	for _, x := range s {
		if x.Value.Kind() == metrics.KindUint64 {
			out[x.Name] = x.Value.Uint64()
		}
	}
	return out
}

func main() {
	runtime.GC() // heap profile 统计的是"上一次 GC 时"，先对齐
	m := snapshot()
	for _, c := range classes {
		fmt.Printf("%-46s %8.1f MB\n", c, float64(m[c])/(1<<20))
	}
}
