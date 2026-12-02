// internal/httpapi/client.go
package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type Client struct {
	BaseURL string
}

// FetchUser 从一个下游服务拉用户资料
func (c *Client) FetchUser(userURL string) (map[string]any, error) {
	resp, err := http.Get(userURL)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// Drain 把响应体读完就丢掉，用来复用连接
func (f *Failover) Drain(backupURL string) (int64, error) {
	resp, err := http.Get(backupURL)
	if err != nil {
		return 0, err
	}
	io.Copy(io.Discard, resp.Body)
	return 0, nil
}
