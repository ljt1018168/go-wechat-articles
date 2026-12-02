// Go 1.23.3
package main

import (
	"context"
	"fmt"
	"time"
)

// 不遵守 ctx 的下游调用（反例）：无条件睡 800ms
func slowDownstreamNoCtx() (string, error) {
	time.Sleep(800 * time.Millisecond)
	return "ok", nil
}

// 遵守 ctx 的下游调用：用 select 监听 ctx.Done()，超时即返回
func slowDownstream(ctx context.Context) (string, error) {
	select {
	case <-time.After(800 * time.Millisecond):
		return "ok", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	// 给 200ms 超时
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	res, err := slowDownstream(ctx)
	fmt.Printf("200ms 超时下返回: res=%q err=%v 耗时=%s\n", res, err, time.Since(start))

	start = time.Now()
	res, _ = slowDownstreamNoCtx()
	fmt.Printf("无超时下返回:     res=%q 耗时=%s\n", res, time.Since(start))
}
