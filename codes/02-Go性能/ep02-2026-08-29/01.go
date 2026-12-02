package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
)

// makeData 生成一批固定数据，复用，避免把时间浪费在分配上。
func makeData(n int) []int {
	d := make([]int, n)
	for i := 0; i < n; i++ {
		d[i] = (i*2654435761 + 97) & 0xffff
	}
	return d
}

// slowHot 是热点：对每一对元素做累加，时间复杂度 O(n^2)。
// 这是 CPU profile 真正想帮我们「揪出来」的那种代码。
func slowHot(d []int) int {
	s := 0
	for i := 0; i < len(d); i++ {
		for j := 0; j < len(d); j++ {
			s += d[i] * d[j]
		}
	}
	return s
}

func main() {
	fast := flag.Bool("fast", false, "使用 O(n) 版本的 hot 函数")
	flag.Parse()

	f, err := os.Create("cpu.prof")
	if err != nil {
		panic(err)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}
	defer pprof.StopCPUProfile()

	d := makeData(6000)
	const rounds = 40
	sum := 0
	for r := 0; r < rounds; r++ {
		sum += slowHot(d) // 先采慢版本这一版热点
	}
	fmt.Println("done", sum)
}
