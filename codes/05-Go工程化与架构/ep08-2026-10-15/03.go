// internal/lab/retry.go（节选）
func Backoff(j Jitter, base, max time.Duration, attempt int, prev time.Duration, r *rand.Rand) time.Duration {
	if base <= 0 || attempt < 1 {
		return 0
	}
	int64n := func(n int64) int64 {
		if r != nil {
			return r.Int64N(n)
		}
		return rand.Int64N(n)
	}
	window := time.Duration(float64(base) * math.Pow(2, float64(attempt-1)))
	if max > 0 && window > max {
		window = max
	}
	switch j {
	case JitterFull:
		return time.Duration(int64n(int64(window)))
	case JitterEqual:
		half := window / 2
		return half + time.Duration(int64n(int64(half)))
	case JitterDecorrelated:
		lo, hi := base, prev*3
		if hi < lo {
			hi = lo
		}
		d := lo + time.Duration(int64n(int64(hi-lo)+1))
		if max > 0 && d > max {
			d = max
		}
		return d
	}
	return window
}
