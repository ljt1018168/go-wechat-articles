// go 1.23，无需任何外部依赖。完整可运行。
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

var totalOpens int64 // 连接被创建的总次数

type demoDriver struct{}

func (demoDriver) Open(name string) (driver.Conn, error) {
	atomic.AddInt64(&totalOpens, 1)
	return &demoConn{}, nil
}

type demoConn struct{}

func (c *demoConn) Prepare(q string) (driver.Stmt, error)    { return &demoStmt{}, nil }
func (c *demoConn) Close() error                             { return nil }
func (c *demoConn) Begin() (driver.Tx, error)                { return &demoTx{}, nil }
func (c *demoConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	return &demoStmt{}, nil
}
func (c *demoConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return &demoTx{}, nil
}
func (c *demoConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	return emptyRows{}, nil
}
func (c *demoConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	return emptyResult{}, nil
}
func (c *demoConn) Ping(ctx context.Context) error        { return nil }
func (c *demoConn) ResetSession(ctx context.Context) error { return nil }

type demoStmt struct{}

func (s *demoStmt) Close() error              { return nil }
func (s *demoStmt) NumInput() int             { return -1 }
func (s *demoStmt) Exec(args []driver.Value) (driver.Result, error) { return emptyResult{}, nil }
func (s *demoStmt) Query(args []driver.Value) (driver.Rows, error)  { return emptyRows{}, nil }

type demoTx struct{}

func (t *demoTx) Commit() error   { return nil }
func (t *demoTx) Rollback() error { return nil }

type emptyRows struct{}

func (emptyRows) Columns() []string              { return []string{} }
func (emptyRows) Close() error                   { return nil }
func (emptyRows) Next([]driver.Value) error      { return io.EOF }

type emptyResult struct{}

func (emptyResult) LastInsertId() (int64, error) { return 0, nil }
func (emptyResult) RowsAffected() (int64, error) { return 0, nil }

func init() { sql.Register("pooldemo", demoDriver{}) }

// open=-1/idle=-1 表示不调用对应 Set，使用 database/sql 默认值
func newDB(open, idle int, lifetime, idleTime time.Duration) *sql.DB {
	db, _ := sql.Open("pooldemo", "demo")
	if open >= 0 {
		db.SetMaxOpenConns(open)
	}
	if idle >= 0 {
		db.SetMaxIdleConns(idle)
	}
	if lifetime >= 0 {
		db.SetConnMaxLifetime(lifetime)
	}
	if idleTime >= 0 {
		db.SetConnMaxIdleTime(idleTime)
	}
	return db
}

func runBurst(db *sql.DB, n int) {
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rows, err := db.QueryContext(context.Background(), "SELECT 1")
			if err != nil {
				return
			}
			rows.Close()
		}()
	}
	wg.Wait()
}

func burstExp(label string, open, idle int) {
	db := newDB(open, idle, 0, 0)
	defer db.Close()
	atomic.StoreInt64(&totalOpens, 0)
	const concurrency = 50
	runBurst(db, concurrency)
	time.Sleep(60 * time.Millisecond)
	runBurst(db, concurrency)
	time.Sleep(60 * time.Millisecond)
	s := db.Stats()
	fmt.Printf("[%s] opens=%d MaxIdleClosed=%d WaitCount=%d WaitDuration=%v Open=%d Idle=%d\n",
		label, atomic.LoadInt64(&totalOpens), s.MaxIdleClosed, s.WaitCount,
		s.WaitDuration.Round(time.Millisecond), s.OpenConnections, s.Idle)
}

func main() {
	burstExp("默认(不配置: open=inf idle=2)", -1, -1)
	burstExp("只调MaxOpen=50(忘了idle, idle=2)", 50, 2)
	burstExp("调优(open=50 idle=50)", 50, 50)
	burstExp("池太小(open=5 idle=5)", 5, 5)
}
