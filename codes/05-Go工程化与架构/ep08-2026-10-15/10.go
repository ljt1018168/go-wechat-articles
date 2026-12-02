// internal/lab/retry.go（节选）
func RetryableHTTP(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false // 上游都放弃了，重试等于跟上游对着干
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if he, ok := errors.AsType[*HTTPError](err); ok { // Go 1.26 的泛型 As
		switch {
		case he.Status >= 500:
			return true
		case he.Status == 429, he.Status == 408:
			return true
		default:
			return false
		}
	}
	return true
}
