// Go 1.23.3
ch := make(chan int, 1)
ch <- 7 // 缓冲满
select {
case ch <- 100:
    fmt.Println("发送成功")
default:
    fmt.Println("缓冲已满，非阻塞发送走 default（没有阻塞！）")
}
