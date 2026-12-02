mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", h) // 先注册通配
mux.HandleFunc("GET /users/me", h)  // 后注册字面量
