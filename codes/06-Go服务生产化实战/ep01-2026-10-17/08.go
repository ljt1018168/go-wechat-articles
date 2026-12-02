// 第一版写法：仓储方法收一个 string
func (d *DB) ListOrdersV1(ctx context.Context, tenantID, status string) ([]Order, error)

// 某个 handler 里，租户是这么来的（当时还没中间件）
tenantID := r.URL.Query().Get("tenant")   // 拿不到就是 ""
