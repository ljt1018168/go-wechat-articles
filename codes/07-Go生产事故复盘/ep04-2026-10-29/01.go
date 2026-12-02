// Demo 1：忘记关 Body 的最小可运行复现（Go 1.23.3）
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
)

// 错误写法：非 200 提前返回，body 既没读也没关
func fetchBuggy(c *http.Client, url string) error {
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %d", resp.StatusCode) // ← 泄漏点
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// 正确写法：拿到 resp 的第一时间就 defer Close，再判状态码
func fetchFixed(c *http.Client, url string) error {
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %d", resp.StatusCode)
	}
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

func main() {
	// 一半请求返回 500
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n%2 == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"upstream unavailable"}`))
			return
		}
		w.Write([]byte(`{"code":0,"data":"ok"}`))
	}))
	defer srv.Close()

	c := &http.Client{}
	fmt.Println("起始 goroutine:", runtime.NumGoroutine())

	for i := 0; i < 200; i++ {
		_ = fetchBuggy(c, srv.URL)
	}
	fmt.Println("buggy 200 次之后 goroutine:", runtime.NumGoroutine())

	for i := 0; i < 200; i++ {
		_ = fetchFixed(c, srv.URL)
	}
	fmt.Println("再跑 fixed 200 次之后 goroutine:", runtime.NumGoroutine())
}
