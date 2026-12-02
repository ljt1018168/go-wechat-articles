if req.GetUserId() == "slow" {
	select {
	case <-time.After(300 * time.Millisecond):
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}
