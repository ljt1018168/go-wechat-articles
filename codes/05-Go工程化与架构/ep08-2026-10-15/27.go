// internal/lab/virtual_test.go（节选）
func TestRetryBackoffExact(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var sleeps []time.Duration
		_, attempts, err := Retry(context.Background(), Policy{
			MaxAttempts: 4,
			Base:        100 * time.Millisecond,
			Jitter:      JitterNone,
			Sleep: func(ctx context.Context, d time.Duration) error {
				sleeps = append(sleeps, d)
				return RealSleep(ctx, d) // bubble 里这个 Sleep 走虚拟时钟
			},
		}, func(ctx context.Context, attempt int) (int, error) {
			if attempt < 4 {
				return 0, errors.New("downstream 503")
			}
			return 200, nil
		})

		if fmt.Sprint(sleeps) != fmt.Sprint([]time.Duration{
			100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond,
		}) {
			t.Fatalf("退避序列 = %v", sleeps)
		}
	})
}
