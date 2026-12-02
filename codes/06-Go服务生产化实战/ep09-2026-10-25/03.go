// main.go —— 一个能被 SIGTERM 优雅关掉的 HTTP 服务
// go 1.23.3 / 只依赖标准库
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	port := flag.Int("port", 18100, "listen port")
	preStop := flag.Duration("prestop", 0, "收到 SIGTERM 后先睡多久再关监听")
	timeout := flag.Duration("timeout", 10*time.Second, "Shutdown 的等待上限")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(10 * time.Millisecond):
		case <-r.Context().Done():
			return
		}
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select { // 模拟一个要跑很久的请求，比如导出、聚合
		case <-time.After(8 * time.Second):
		case <-r.Context().Done():
			return
		}
		fmt.Fprintln(w, "slow ok")
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ready")
	})

	srv := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", *port), Handler: mux}

	shutdownDone := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sig
		defer close(shutdownDone)
		if *preStop > 0 {
			time.Sleep(*preStop) // 关键：先别关监听，等摘流传播
		}
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			fmt.Println("shutdown error:", err) // 宽限期不够，有请求没跑完
			_ = srv.Close()
		}
	}()

	fmt.Println("listening on", *port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
	<-shutdownDone // 关键：必须等 Shutdown 真跑完，否则等于没优雅退出
}
