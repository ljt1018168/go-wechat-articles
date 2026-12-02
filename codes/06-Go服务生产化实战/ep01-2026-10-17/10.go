func (d *DB) ListOrders(ctx context.Context, s Scope, status string) ([]Order, error)
func (d *DB) GetOrder(ctx context.Context, s Scope, id string) (Order, error)
func (d *DB) CountOrders(ctx context.Context, s Scope, status string) (int, error)
