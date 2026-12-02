func (w *Worker) handlePayment(ctx context.Context, j Job) error {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // 没走到 Commit 就自动回滚

	// 幂等键来自业务事实，不是这次投递的 uuid
	key := j.Payload // 例如 "order-1001:pay"

	res, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO idem(idem_key, status) VALUES(?, 'pending')`, key)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return tx.Commit() // 已处理过，直接结束
	}

	if err := charge(ctx, tx, key); err != nil {
		return err // 回滚：幂等位跟着一起回滚，下次还能重来
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE idem SET status='done' WHERE idem_key=?`, key); err != nil {
		return err
	}
	return tx.Commit()
}
