// 正确：把请求 context 传下去，超时/取消会真正作用到这次查询
row := db.QueryRowContext(r.Context(), "SELECT name FROM users WHERE id = ?", id)

// 事务同理，ctx 贯穿整个事务；ctx 取消时 sql 包会自动回滚
tx, err := db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

//  outgoing HTTP 调用也要带 context（NewRequestWithContext 是 Go 1.13 加的）
req, _ := http.NewRequestWithContext(r.Context(), "GET", upstreamURL, nil)
