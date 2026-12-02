// 慢消费者：每个 item 100µs
consume := func(ch <-chan int, done chan<- struct{}) {
    for range ch {
        time.Sleep(100 * time.Microsecond)
    }
    close(done)
}
