db, err := sql.Open("mysql", dsn)
if err != nil {
    log.Fatal(err)
}
// 关键：Open 不建连，Ping 才建。用带超时的 context 探活，启动即失败。
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := db.PingContext(ctx); err != nil {
    log.Fatalf("数据库连不上: %v", err)
}
defer db.Close()
