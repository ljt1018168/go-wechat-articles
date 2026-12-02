// Go 1.23.3
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// 方案 1：atomic.Int64（Go 1.19+ 类型化原子）
type AtomicCounter struct {
	n atomic.Int64
}

func (c *AtomicCounter) Inc()     { c.n.Add(1) }
func (c *AtomicCounter) Value() int64 { return c.n.Load() }

// 方案 2：sync.Mutex（通用互斥）
type MutexCounter struct {
	mu sync.Mutex
	n  int64
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}
func (c *MutexCounter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// 方案 3：channel 传递所有权（回到 ep02：别共享，传消息）
type chanReq struct {
	inc bool
	ret chan int64
}

type ChanCounter struct {
	ops chan chanReq
}

func NewChanCounter() *ChanCounter {
	c := &ChanCounter{ops: make(chan chanReq)}
	go c.run()
	return c
}
func (c *ChanCounter) run() {
	var n int64
	for r := range c.ops {
		if r.inc {
			n++
		} else {
			r.ret <- n
		}
	}
}
func (c *ChanCounter) Inc() {
	c.ops <- chanReq{inc: true}
}
func (c *ChanCounter) Value() int64 {
	r := chanReq{ret: make(chan int64, 1)}
	c.ops <- r
	return <-r.ret
}
func (c *ChanCounter) Close() { close(c.ops) }

func main() {
	const goroutines = 50
	const per = 1000
	total := int64(goroutines * per)

	run := func(name string, inc func(), value func() int64, cleanup func()) {
		var wg sync.WaitGroup
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < per; j++ {
					inc()
				}
			}()
		}
		wg.Wait()
		v := value()
		if cleanup != nil {
			cleanup()
		}
		fmt.Printf("%-10s 结果=%d 期望=%d 正确=%v\n", name, v, total, v == total)
	}

	var a AtomicCounter
	run("atomic", a.Inc, a.Value, nil)

	var m MutexCounter
	run("mutex", m.Inc, m.Value, nil)

	c := NewChanCounter()
	run("channel", c.Inc, c.Value, c.Close)
}
