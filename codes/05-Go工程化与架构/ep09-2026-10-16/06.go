// Shed 是最小号的过载保护：并发满了直接拒绝，不排队。
// 排队会把延迟无限拉长，最后所有请求一起超时。
func Shed(maxInFlight int64, log *slog.Logger, next http.Handler) http.Handler {
	var inflight atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if inflight.Add(1) > maxInFlight {
			inflight.Add(-1)
			w.Header().Set("X-Shed", "1")
			http.Error(w, "server busy", http.StatusServiceUnavailable)
			return
		}
		defer inflight.Add(-1)
		next.ServeHTTP(w, r)
	})
}
