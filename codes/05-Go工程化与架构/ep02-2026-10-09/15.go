type UserGetter interface {
	Get(ctx context.Context, id int64) (*store.User, error)
}

type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}
