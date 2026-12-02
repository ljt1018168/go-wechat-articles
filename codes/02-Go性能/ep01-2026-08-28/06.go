func isCond(b byte) bool {
	return b%3 == 1 && b%7 == 2 && b%17 == 11 && b%31 == 9
}

var sinkBool bool

func BenchmarkIsCondWrong(b *testing.B) {
	for i := 0; i < b.N; i++ {
		isCond(201) // 结果没被使用
	}
}

func BenchmarkIsCondRight(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkBool = isCond(201) // 用全局变量接住结果
	}
}
