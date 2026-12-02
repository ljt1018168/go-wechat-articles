package main

import (
	"context"
	"fmt"
	"time"
)

// RunTicker 每 period 执行一次 fn，直到 ctx 结束。
// 返回时保证 ticker 已 Stop、goroutine 已退出。
func RunTicker(ctx context.Context, period time.Duration, fn func(context.Context)) {
	t := time.NewTicker(period)
	defer t.Stop() // 这里 defer 有用，因为函数会返回

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fn(ctx)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		RunTicker(ctx, 100*time.Millisecond, func(ctx context.Context) {
			fmt.Println("tick at", time.Now().Format("15:04:05.000"))
		})
	}()

	<-done
	fmt.Println("worker exited cleanly")
}
