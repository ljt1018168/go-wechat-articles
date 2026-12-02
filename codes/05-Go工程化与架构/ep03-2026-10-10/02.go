// internal/store/mysql.go
const mysqlDSN = "root:SuperSecret123@tcp(127.0.0.1:3306)/orders"

func (r *Repo) ListByUser(userID int64) ([]Order, error) {
	rows, err := r.db.Query("SELECT id, amount FROM orders WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	out := make([]Order, 0, 8)
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.Amount); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		out = append(out, o)
	}
	return out, nil
}

func (r *Repo) CountAll() int {
	var n int
	r.db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&n)
	return n
}
