func BenchmarkContextValue(b *testing.B) {
	ctx := context.WithValue(context.Background(), k, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ctx.Value(k).(int)
	}
}
func BenchmarkExplicitParam(b *testing.B) {
	v := 42
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = v
	}
}
