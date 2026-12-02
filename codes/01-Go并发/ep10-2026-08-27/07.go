// Go 1.23.3
// semaphore 给扇出加并发度上限
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

func process(n, limit int) (peakDelta int, elapsed time.Duration) {
	start := time.Now()
	before := runtime.NumGoroutine()
	var mu sync.Mutex
	peak := before
	sem := semaphore.NewWeighted(int64(limit))
	g, ctx := errgroup.WithContext(context.Background())
	for i := 0; i < n; i++ {
		_ = sem.Acquire(ctx, 1) // 满则阻塞，控制并发度
		g.Go(func() error {
			defer sem.Release(1)
			time.Sleep(5 * time.Millisecond)
			cur := runtime.NumGoroutine()
			mu.Lock()
			if cur > peak {
				peak = cur
			}
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	return peak - before, time.Since(start)
}
