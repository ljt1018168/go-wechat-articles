// Go 1.23.3
// signal.NotifyContext 做优雅退出
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second): // 模拟一个慢请求
			fmt.Fprintln(w, "hello")
		case <-r.Context().Done(): // 请求级取消
			http.Error(w, "request cancelled", http.StatusServiceUnavailable)
		}
	})
	srv := &http.Server{Addr: ":8099", Handler: mux}
	go func() { _ = srv.ListenAndServe() }()

	<-ctx.Done() // 等到关闭信号
	log.Println("收到关闭信号，开始优雅退出")

	// 注意：shutdown 的超时不能用已被取消的 signal ctx，否则 Shutdown 立刻返回、in-flight 被丢
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown error:", err)
	}
	log.Println("优雅退出完成")
}
