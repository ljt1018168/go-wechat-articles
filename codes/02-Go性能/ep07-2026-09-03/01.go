package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1)
	fmt.Printf("go=%s GOMAXPROCS=%d GODEBUG=%q\n",
		runtime.Version(), runtime.GOMAXPROCS(0), os.Getenv("GODEBUG"))

	// 一个"纯计算"死循环：没有函数调用、没有 channel、没有 syscall。
	// 编译器不会在里面插入协作式抢占检查点。
	go func() {
		x := 0
		for {
			x++
			if x < 0 { // 溢出前永不成立
				fmt.Println(x)
			}
		}
	}()

	start := time.Now()
	for i := 1; i <= 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("tick %d 期望=%dms 实际=%v\n",
			i, i*100, time.Since(start).Round(time.Millisecond))
	}
	fmt.Println("main 正常结束")
}
