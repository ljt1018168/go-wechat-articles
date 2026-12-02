package main

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1)

	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		panic(err)
	}
	r, w := fds[0], fds[1]
	_ = w // 故意不写，读端永远阻塞

	const N = 100
	for i := 0; i < N; i++ {
		go func() {
			buf := make([]byte, 1)
			_, _ = syscall.Read(r, buf) // 阻塞在内核里
		}()
	}

	fmt.Printf("已启动 %d 个阻塞读 goroutine，GOMAXPROCS=%d\n", N, runtime.GOMAXPROCS(0))
	time.Sleep(1 * time.Second)
}
