func recoverMW() Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            rec := &statusRecorder{ResponseWriter: w}
            defer func() {
                if p := recover(); p != nil {
                    if rec.status == 0 { // 下游还没写任何响应才补 500
                        rec.WriteHeader(http.StatusInternalServerError)
                        _, _ = rec.Write([]byte("internal error"))
                    }
                    fmt.Printf("[panic] recovered: %v\n", p)
                }
            }()
            next.ServeHTTP(rec, r)
        })
    }
}
