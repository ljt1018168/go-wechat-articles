// go1.23
package main

import (
	"context"
	"database/sql"
	"fmt"
)

// transfer 在单个事务里完成"扣款 + 入账"，要么都成功要么都失败。
func transfer(ctx context.Context, db *sql.DB, from, to int64, amount int64) error {
	// nil = 用驱动/库的默认隔离级别；ctx 会在事务期间一直生效
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	// 安全网：任何提前 return 都会触发它；Commit 成功后再调用是 no-op
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, from); err != nil {
		return fmt.Errorf("debit %d: %w", from, err)
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, to); err != nil {
		return fmt.Errorf("credit %d: %w", to, err)
	}
	// 只有走到这里才提交；前面任何错误都走 defer Rollback
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
