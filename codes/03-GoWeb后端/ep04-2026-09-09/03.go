func queryUser(ctx context.Context, id int) (string, error) {
	select {
	case <-time.After(800 * time.Millisecond): // 模拟数据库真正返回
		return fmt.Sprintf("user-%d", id), nil
	case <-ctx.Done():
		return "", fmt.Errorf("queryUser(%d) 被取消: %w", id, ctx.Err())
	}
}
