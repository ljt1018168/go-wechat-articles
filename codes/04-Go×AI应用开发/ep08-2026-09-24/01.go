// 只有可恢复的瞬时错误才重试
func shouldRetry(code int) bool {
	switch code {
	case http.StatusTooManyRequests, // 429 限流
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout:      // 504
		return true
	}
	return false
}
