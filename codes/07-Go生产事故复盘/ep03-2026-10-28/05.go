package main

// GOMEMLIMIT=64MiB 下只做 mmap：看 GC 和 total 有没有反应
import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"syscall"
	"time"
)

func stat(name string) float64 {
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	return float64(s[0].Value.Uint64()) / (1 << 20)
}

func gc() uint64 {
	s := []metrics.Sample{{Name: "/gc/cycles/total:gc-cycles"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

func main() {
	runtime.GC()
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("baseline  : gc=%d total=%.1fMB\n", gc(), stat("/memory/classes/total:bytes"))

	b, err := syscall.Mmap(-1, 0, 512<<20, syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		panic(err)
	}
	for i := 0; i < len(b); i += 4096 { // 逐页踩一脚，逼内核真分配物理页
		b[i] = 1
	}
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("after mmap: gc=%d total=%.1fMB\n", gc(), stat("/memory/classes/total:bytes"))
	runtime.KeepAlive(b)
}
