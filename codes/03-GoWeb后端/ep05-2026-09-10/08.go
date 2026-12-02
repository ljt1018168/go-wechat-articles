db, err := sql.Open(driver, dsn)
if err != nil {
    log.Fatal(err)
}
// 1) 启动即探活，别等第一个请求才爆
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := db.PingContext(ctx); err != nil {
    log.Fatalf("数据库连不上: %v", err)
}

// 2) 连接池：按"DB max_connections ÷ Pod 数 × 0.8"定 MaxOpenConns
db.SetMaxOpenConns(40)      // 举例：单实例
db.SetMaxIdleConns(40)      // 跟 MaxOpenConns 走，稳态流量零 churn
db.SetConnMaxLifetime(5 * time.Minute)   // 小于代理/LB 的 idle kill 阈值
db.SetConnMaxIdleTime(2 * time.Minute)   // Go 1.15+，安静期自动缩池

// 3) 业务代码：Query 必 defer rows.Close()，所有 DB 调用带 context 超时
rows, err := db.QueryContext(ctx, "SELECT id FROM users WHERE age > ?", 18)
if err != nil {
    return err
}
defer rows.Close() // 少了这行，连接就泄漏
