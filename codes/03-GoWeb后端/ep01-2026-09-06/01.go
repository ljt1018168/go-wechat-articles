package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// slowRead 模拟慢客户端：连上、发完请求，然后 1 字节/300ms 慢慢读。
func slowRead(addr string, live time.Duration) {
	conn, _ := net.Dial("tcp", addr)
	defer conn.Close()
	fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: x\r\n\r\n")
	buf := make([]byte, 1)
	deadline := time.Now().Add(live)
	for time.Now().Before(deadline) {
		_ = conn.SetReadDeadline(time.Now().Add(350 * time.Millisecond))
		if _, err := conn.Read(buf); err != nil {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func main() {
	var counter int64 // 统计当前被卡住的 handler goroutine 数
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&counter, 1)
		defer atomic.AddInt64(&counter, -1)
		body := strings.Repeat("x", 2<<20) // 2MB
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, body) // 客户端不读 -> 卡在这里
	})

	// 场景 A：默认零超时（复现 http.ListenAndServe 的行为）
	ts := httptest.NewUnstartedServer(mux)
	ts.Config.ReadTimeout, ts.Config.WriteTimeout, ts.Config.IdleTimeout = 0, 0, 0
	ts.Start()

	var wg sync.WaitGroup
	for i := 0; i < 60; i++ { // 60 个慢客户端
		wg.Add(1)
		go func() {
			defer wg.Done()
			slowRead(ts.Listener.Addr().String(), 4*time.Second)
		}()
	}
	time.Sleep(2 * time.Second)
	fmt.Println("零超时, 活跃 handler =", atomic.LoadInt64(&counter))
	ts.Close()
}
