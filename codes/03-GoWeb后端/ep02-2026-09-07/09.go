func logging() Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            rec := &statusRecorder{ResponseWriter: w}
            next.ServeHTTP(rec, r)
            fmt.Printf("[log] %-6s %-10s status=%d bytes=%d dur=%s\n",
                r.Method, r.URL.Path, rec.status, rec.written, time.Since(start).Round(time.Millisecond))
        })
    }
}
