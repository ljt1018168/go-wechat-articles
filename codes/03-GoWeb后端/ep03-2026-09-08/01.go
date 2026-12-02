package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	// 方法 + 单段通配：{id} 匹配恰好一个路径段，值通过 r.PathValue("id") 取
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "GET user %s", r.PathValue("id"))
	})
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "created")
	})
	// 多段通配：{path...} 吞掉剩余所有段（含斜杠）
	mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "file: %s", r.PathValue("path"))
	})
	// {$} 只匹配带尾斜杠的 /posts/
	mux.HandleFunc("GET /posts/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "posts index (trailing slash only)")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// 不跟随重定向，才能看清 ServeMux 真实返回的状态码（否则 301 会被自动跟成 200）
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	call := func(method, path string) {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		resp, err := noRedirect.Do(req)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("%-5s %-18s -> %d Allow=%-12q body=%q\n",
			method, path, resp.StatusCode, resp.Header.Get("Allow"), strings.TrimSpace(string(body)))
	}
	call("GET", "/users/42")
	call("POST", "/users")
	call("DELETE", "/users/42") // 没注册 DELETE，看 mux 怎么回
	call("GET", "/files/docs/a/b.txt")
	call("GET", "/posts/")
	call("GET", "/posts")
}
