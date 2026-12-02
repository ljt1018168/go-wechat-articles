func business(tr trace.Tracer) {
	ctx := context.Background()
	ctx, span := tr.Start(ctx, "handleOrder")
	defer span.End()

	base.Info("1 没有 ctx 的 Info")                    // 纯 Info()
	base.InfoContext(ctx, "2 span 活跃 InfoContext")    // 理想情况
	base.With("order_id", "ORD-1").InfoContext(ctx, "3 带字段的 InfoContext")

	// 4）goroutine 里正确传 ctx
	go func() { base.InfoContext(ctx, "4 goroutine 带 ctx") }()
	// 5）goroutine 里用了 context.Background()
	go func() { base.InfoContext(context.Background(), "5 goroutine 丢 ctx") }()

	span.End()
	base.InfoContext(ctx, "6 span.End() 之后")
}
