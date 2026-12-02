func demoCause() {
	ctx, cancel := context.WithTimeoutCause(context.Background(), 150*time.Millisecond,
		errors.New("下游 RPC 等待超过 150ms"))
	defer cancel()

	select {
	case <-time.After(500 * time.Millisecond):
		fmt.Println("下游返回")
	case <-ctx.Done():
		fmt.Printf("被取消: %v\n", ctx.Err())
		fmt.Printf("取消原因(Cause): %v\n", context.Cause(ctx))
	}
}
