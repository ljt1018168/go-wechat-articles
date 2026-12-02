// 坏人：起一个后台 goroutine 做工作，但完全不接管 ctx，请求结束它还在跑
func spawnBad(ctx context.Context) {
	go func() {
		for {
			time.Sleep(1 * time.Second)
			fmt.Println("[bad] 后台还在跑（goroutine 泄漏中）")
		}
	}()
}

// 好人：后台 goroutine 监听 ctx.Done()，请求结束就退出
func spawnGood(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("[good] 收到取消信号，退出后台 goroutine")
				return
			case <-time.After(1 * time.Second):
				fmt.Println("[good] 后台工作中")
			}
		}
	}()
}
