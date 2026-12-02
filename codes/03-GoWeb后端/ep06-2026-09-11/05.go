go func() {
	time.Sleep(600 * time.Millisecond)   // 外部调用在事务【外】
	tx, _ := db.BeginTx(ctx, nil)
	defer tx.Rollback()
	tx.ExecContext(ctx, "INSERT ...")
	tx.Commit()
}()
