mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 走到这里说明前面的具体路由都没命中
	http.NotFound(w, r) // 或渲染你自己的 404
})
