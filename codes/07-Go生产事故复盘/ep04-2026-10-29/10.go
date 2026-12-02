// 一个"不会漏连接"的出站客户端（Go 1.23.3，全部标准库）
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"time"
)

// ---- 连接计量器：让泄漏在撞限之前就能被看见 ----

type ConnTracker struct {
	open  int64
	total int64
	max   int64
}

func (t *ConnTracker) Open() int64  { return atomic.LoadInt64(&t.open) }
func (t *ConnTracker) Total() int64 { return atomic.LoadInt64(&t.total) }
func (t *ConnTracker) Max() int64   { return atomic.LoadInt64(&t.max) }

type trackedConn struct {
	net.Conn
	closeOnce sync.Once
	t         *ConnTracker
}

func (c *trackedConn) Close() error {
	err := c.Conn.Close()
	c.closeOnce.Do(func() { atomic.AddInt64(&c.t.open, -1) })
	return err
}

// ---- 生产用客户端 ----

const maxDrain = 1 << 20 // 丢弃 body 时最多读 1MB，防止被超大响应拖死

type API struct {
	client  *http.Client
	tracker *ConnTracker
}

func NewAPI() *API {
	t := &ConnTracker{}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 200
	tr.MaxIdleConnsPerHost = 32
	tr.MaxConnsPerHost = 64 // 背压：下游再慢也不会把连接开到天上
	tr.IdleConnTimeout = 90 * time.Second

	dialer := &net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := dialer.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		atomic.AddInt64(&t.total, 1)
		cur := atomic.AddInt64(&t.open, 1)
		for {
			m := atomic.LoadInt64(&t.max)
			if cur <= m || atomic.CompareAndSwapInt64(&t.max, m, cur) {
				break
			}
		}
		return &trackedConn{Conn: c, t: t}, nil
	}
	return &API{
		client:  &http.Client{Transport: tr, Timeout: 10 * time.Second},
		tracker: t,
	}
}

// GetJSON：无论成功失败、无论状态码，body 一定被处理干净
func (a *API) GetJSON(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	// 关键：拿到 resp 的第一件事就是 defer，之后任何 return 都不可能漏
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrain))
		resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxDrain)).Decode(out)
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"code":0,"msg":"ok"}`))
	}))
	defer srv.Close()

	a := NewAPI()
	var out struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	for i := 0; i < 500; i++ {
		if err := a.GetJSON(context.Background(), srv.URL, &out); err != nil {
			fmt.Println("err:", err)
			return
		}
	}
	fmt.Printf("500 次请求后：当前打开连接=%d 累计建连=%d 峰值=%d\n",
		a.tracker.Open(), a.tracker.Total(), a.tracker.Max())
}
