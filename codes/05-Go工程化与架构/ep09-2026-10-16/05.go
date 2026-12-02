// MarkPaidDualWrite 先提交数据库，再去发消息。
// 消息发失败时数据库里已经写着 paid，而事件永久丢了——没有任何地方记录这次失败。
func (s *Store) MarkPaidDualWrite(ctx context.Context, orderID string, publish func() error) error {
	if err := setOrderStatus(ctx, s.db, orderID, "paid"); err != nil {
		return err
	}
	return publish()
}

// MarkPaidOutbox 把"改状态"和"写事件"放进同一个本地事务。
func (s *Store) MarkPaidOutbox(ctx context.Context, orderID, topic, payload string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := setOrderStatus(ctx, tx, orderID, "paid"); err != nil {
		return err
	}
	if err := insertOutbox(ctx, tx, topic, payload); err != nil {
		return err
	}
	return tx.Commit()
}
