type benchFakeUsers struct{ u *store.User }

func (f *benchFakeUsers) Get(_ context.Context, _ int64) (*store.User, error) {
	return f.u, nil
}
