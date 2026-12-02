// 推荐：errgroup + 信号量，任意任务出错立即取消其余任务
func RunPool(ctx context.Context, tasks []int, workers int, fn func(context.Context, int) error) error {
	sem := make(chan struct{}, workers)
	g, ctx := errgroup.WithContext(ctx)
	for _, t := range tasks {
		t := t
		if err := sem.Acquire(ctx, 1); err != nil { // 取消时抢不到配额
			return err
		}
		g.Go(func() error {
			defer sem.Release(1)
			return fn(ctx, t)
		})
	}
	return g.Wait() // 任一 fn 返回 error，ctx 自动取消，其余任务收尾
}
