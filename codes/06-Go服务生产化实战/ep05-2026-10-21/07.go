res, err := tx.ExecContext(ctx,
	`INSERT OR IGNORE INTO idem(idem_key, status) VALUES(?, 'pending')`, key)
if err != nil {
	return err
}
if n, _ := res.RowsAffected(); n == 0 {
	return nil // 这件事已经有人办过（或正在办），跳过业务动作
}
