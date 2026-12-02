// Go 1.23.3
func leakingWorker() {
	ch := make(chan int)
	go func() {
		<-ch // 永远阻塞
	}()
}

func TestLeakDetected(t *testing.T) {
	defer goleak.VerifyNone(t)
	leakingWorker()
}
