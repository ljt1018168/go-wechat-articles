func FromContext(ctx context.Context) (ID, error) {
	id, ok := ctx.Value(ctxKey{}).(ID)
	if !ok || !id.Valid() {
		return "", ErrMissing   // 绝不返回 "" 让你去判空
	}
	return id, nil
}
