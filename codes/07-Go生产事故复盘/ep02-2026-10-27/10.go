// 池只有 1，被一条 SLEEP(2) 占着，然后发一条 SELECT 1
ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
err := db.QueryRowContext(ctx, "SELECT 1").Scan(&x)
// 实测 302ms 返回，err = context deadline exceeded
