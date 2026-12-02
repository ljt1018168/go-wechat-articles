// 指数 + full jitter，Go 1.22 起用 math/rand/v2
base := time.Second << (attempt - 1)
delay := time.Duration(rand.Int64N(int64(base)))
