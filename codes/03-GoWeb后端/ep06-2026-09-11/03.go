db.SetMaxOpenConns(1)

go func() {
	tx, _ := db.BeginTx(ctx, nil)
	defer tx.Rollback()
	time.Sleep(600 * time.Millisecond)   // 模拟事务里调了一次慢 HTTP
	tx.ExecContext(ctx, "INSERT ...")
	tx.Commit()
}()
// 第二个 goroutine 同上
