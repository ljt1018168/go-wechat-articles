srv := &http.Server{
	Addr:              ":8080",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second, // Slowloris 防线，优先设
	ReadTimeout:       5 * time.Second, // 含 body 的整段读取
	WriteTimeout:      10 * time.Second, // 响应写入上限
	IdleTimeout:       120 * time.Second, // keep-alive 空闲回收
	MaxHeaderBytes:    1 << 20, // 1MB，防头部撑爆内存
}
