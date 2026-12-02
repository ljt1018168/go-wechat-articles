// 错误 1：循环变量闭包捕获，所有 goroutine 拿到同一个 i
for i := 0; i < 3; i++ {
    go func() {
        fmt.Println(i) // 大概率全打印 3
    }()
}
// 正确：把 i 作为参数传进去
for i := 0; i < 3; i++ {
    go func(n int) { fmt.Println(n) }(i)
}
