// Go 1.23.3 / package main
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// enter 统计「同时在跑的 worker」峰值，比 runtime.NumGoroutine 更聚焦业务本身。
func enter(inflight, peak *int64) func() {
	n := atomic.AddInt64(inflight, 1)
	for {
		p := atomic.LoadInt64(peak)
		if n > p && atomic.CompareAndSwapInt64(peak, p, n) {
			break
		} else if n <= p {
			break
		}
	}
	return func() { atomic.AddInt64(inflight, -1) }
}

// acquire：在 ctx 存活时占用一个配额，否则返回 ctx 错误（支持取消）。
func acquire(ctx context.Context, sem chan struct{}) error {
	select {
	case sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
