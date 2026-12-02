results := make(chan string)
go func() {
	results <- doSearch() // 如果调用方提前 return，没人收，这个 goroutine 永远卡在发送
}()
// 调用方如果走了别的 return 路径，results 再也没人读
