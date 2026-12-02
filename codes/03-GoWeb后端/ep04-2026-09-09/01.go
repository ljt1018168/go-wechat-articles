package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

// 好人写法：handler 全程用 r.Context()，循环里检查 ctx.Done()
func goodHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := time.Now()
	for i := 0; i < 20; i++ {
		select {
		case <-ctx.Done():
			fmt.Printf("[good] 客户端断开，第 %d 轮提前退出，实际干活 %v\n", i, time.Since(start))
			return
		default:
		}
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Printf("[good] 正常完成 20 轮，耗时 %v\n", time.Since(start))
}

// 坏人写法：自己用 context.Background() 起了个独立超时，完全不接管 r.Context()
func badHandler(w http.ResponseWriter, r *http.Request) {
	// 注意：这里没有用 r.Context()，客户端断开对它毫无影响
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	start := time.Now()
	for i := 0; i < 20; i++ {
		select {
		case <-ctx.Done():
			fmt.Printf("[bad]  自带 ctx 取消，第 %d 轮退出，实际干活 %v\n", i, time.Since(start))
			return
		default:
		}
		time.Sleep(200 * time.Millisecond)
	}
	// 自带 4s 超时刚好压线，循环先跑完——客户端早就走了，这 4s 全是白干
	fmt.Printf("[bad]  自带 ctx 没拦住，硬跑了 20 轮，耗时 %v（客户端早跑了）\n", time.Since(start))
}
