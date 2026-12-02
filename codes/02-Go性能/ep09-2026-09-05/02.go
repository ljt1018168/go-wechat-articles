func BenchmarkRenderLineNaive(b *testing.B) {
	l := sampleLog
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = renderLineNaive(l)
	}
}
