mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", getUser)     // method + 单段通配
mux.HandleFunc("POST /users", createUser)
mux.HandleFunc("GET /files/{path...}", getFile) // {path...} 匹配剩余所有段

func getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // 取通配值，这是 Go 1.22 新增的 Request 方法
	// ...
}
