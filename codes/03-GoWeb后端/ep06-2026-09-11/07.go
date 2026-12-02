tx, _ := db.BeginTx(ctx, nil)
defer tx.Rollback()

db.ExecContext(ctx, "INSERT via db.Exec") // ❌ 走的是池里另一根连接，不在事务里
tx.ExecContext(ctx, "INSERT via tx.Exec") // ✅ 走事务这根连接

tx.Rollback() // 只回滚了 tx 这根连接上的写入
