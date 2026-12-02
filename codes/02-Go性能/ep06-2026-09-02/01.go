package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	marker := 42
	var p sync.Pool
	p.New = func() any { return new(int) } // Get 取不到时才调用，返回 0 值

	// 实验一：Put 之后挨一次 GC，对象还在吗？
	p.Put(&marker)
	runtime.GC() // 第一次 GC：local 整体搬到 victim
	got := p.Get().(*int)
	fmt.Printf("第一次 GC 后 Get -> %d（期望 42，说明从 victim 取回了）\n", *got)

	// 实验二：再挨一次 GC，这次对象该没了（victim 被丢弃，走 New）
	p.Put(&marker)
	runtime.GC()
	runtime.GC() // 连续两次 GC
	got2 := p.Get().(*int)
	fmt.Printf("连续两次 GC 后 Get -> %d（期望 0，说明 New 新建）\n", *got2)
}
