go func(ctx context.Context) {
	for {
		select {
		case job := <-workCh:
			process(job)
		case <-ctx.Done():
			return // 干净的退出路径
		}
	}
}(ctx)
