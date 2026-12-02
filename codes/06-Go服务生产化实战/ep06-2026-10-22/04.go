tx, _ := db.BeginTx(ctx, nil)
// 唯一约束就是那道闸门：插不进去说明处理过了
res, err := tx.ExecContext(ctx,
	`INSERT INTO webhook_seen (delivery_id, event_type, received_at) VALUES (?, ?, ?)
	 ON CONFLICT (delivery_id) DO NOTHING`, dlvID, evtType, time.Now().Unix())
if n, _ := res.RowsAffected(); n == 0 {
	tx.Rollback()
	return nil // 重复投递，直接返回 200
}
// 业务写入：和上面那条 INSERT 在同一个事务里
if _, err := tx.ExecContext(ctx,
	`UPDATE accounts SET balance = balance - ? WHERE id = ?`, amount, acctID); err != nil {
	tx.Rollback()
	return err
}
return tx.Commit()
