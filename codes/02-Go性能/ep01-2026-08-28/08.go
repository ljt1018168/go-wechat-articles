// Go 1.24+
func BenchmarkIsCond(b *testing.B) {
	for b.Loop() {
		sinkBool = isCond(201)
	}
}
