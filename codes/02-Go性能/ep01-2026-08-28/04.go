func sumSlice(data []int) int {
	s := 0
	for _, v := range data {
		s += v
	}
	return s
}

// 错误：准备数据写进了被测循环
func BenchmarkWrong(b *testing.B) {
	for i := 0; i < b.N; i++ {
		data := make([]int, 10000) // 每一轮迭代都重新分配一次
		_ = sumSlice(data)
	}
}

// 正确：准备数据放循环外，并告诉框架从这儿开始计时
func BenchmarkRight(b *testing.B) {
	data := make([]int, 10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sumSlice(data)
	}
}
