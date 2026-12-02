package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// 1) Mutex：多个 goroutine 轮流进临界区，数据原地不动
type MutexCounter struct {
	mu sync.Mutex
	n  int64
}

func (c *MutexCounter) Add() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}
func (c *MutexCounter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// 2) atomic：硬件级原子指令，连锁都不进
type AtomicCounter struct {
	n atomic.Int64
}

func (c *AtomicCounter) Add() { c.n.Add(1) }
func (c *AtomicCounter) Value() int64 { return c.n.Load() }

// 3) Channel：拉一个 owner goroutine 独占持有状态，其他人只发 +1 信号
//    这就是「把所有权放进 channel 流动」的思路
type ChanCounter struct {
	inc  chan struct{}
	done chan struct{}
	n    int64
}

func NewChanCounter(buf int) *ChanCounter {
	c := &ChanCounter{inc: make(chan struct{}, buf), done: make(chan struct{})}
	go func() {
		for range c.inc {
			c.n++
		}
		close(c.done)
	}()
	return c
}
func (c *ChanCounter) Add() { c.inc <- struct{}{} }
func (c *ChanCounter) Wait() {
	close(c.inc)
	<-c.done
}
func (c *ChanCounter) Value() int64 { return c.n }
