// Unwrap：Go 1.20+ 的 http.ResponseController 靠它穿透包装拿到底层能力
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Flush：转发，否则 SSE/流式在中间件后面卡住不刷新
func (r *statusRecorder) Flush() {
    if f, ok := r.ResponseWriter.(http.Flusher); ok {
        f.Flush()
    }
}

// Hijack：转发，否则 WebSocket 升级失败
func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
    if h, ok := r.ResponseWriter.(http.Hijacker); ok {
        return h.Hijack()
    }
    return nil, nil, http.ErrNotSupported
}
