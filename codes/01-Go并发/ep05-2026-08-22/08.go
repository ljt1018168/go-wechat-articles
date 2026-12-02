type ctxKey int

const reqIDKey ctxKey = 0

func withReqID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, reqIDKey, id)
}

func reqID(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(reqIDKey).(string)
	return v, ok
}
