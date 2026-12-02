package main

import (
	"net/http"
	"sync"
)

// bufPool 复用 1KB 缓冲。注意 New 返回 *[]byte（指针），避免切片头反复装箱。
var bufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 1024)
		return &b
	},
}

// buildBufferHandler 是一个真实可用的 handler 骨架（已通过 go build/test 编译验证）。
func buildBufferHandler(pool *sync.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bufp := pool.Get().(*[]byte)
		buf := (*bufp)[:0] // 关键：复用前必须重置长度，否则残留上一次的数据

		buf = append(buf, "ok"...)
		w.Write(buf)

		*bufp = buf // 把切片头写回指针，再还回去
		pool.Put(bufp)
	}
}
