func BenchmarkScatterSequential(b *testing.B) {
	for i := 0; i < b.N; i++ {
		for j := 0; j < 4; j++ {
			time.Sleep(200 * time.Microsecond)
		}
	}
}

func BenchmarkScatterErrGroup(b *testing.B) {
	for i := 0; i < b.N; i++ {
		g, _ := errgroup.WithContext(context.Background())
		for j := 0; j < 4; j++ {
			g.Go(func() error { time.Sleep(200 * time.Microsecond); return nil })
		}
		_ = g.Wait()
	}
}
