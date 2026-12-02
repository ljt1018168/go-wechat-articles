// 1. 停止领新任务（先关闸，别让新活儿进来）
close(stopClaim)

// 2. 等手上这些做完，但要有上限
done := make(chan struct{})
go func() { wg.Wait(); close(done) }()
select {
case <-done:
case <-time.After(10 * time.Second): // 超过上限就走第 3 步
}

// 3. 兜底取消，交给租约回收
cancel()
