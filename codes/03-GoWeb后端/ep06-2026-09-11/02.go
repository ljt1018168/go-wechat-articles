// 精简版：只保留编码"连接占用 + 暂存写入"的核心逻辑
type fakeConn struct {
	mu      sync.Mutex
	inTx    bool   // 这根连接当前是否处于事务中
	txStage int64  // 当前事务里暂存了多少写入
}

func (c *fakeConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	c.mu.Lock()
	c.inTx = true
	c.txStage = 0
	c.mu.Unlock()
	return &fakeTx{c: c}, nil
}

func (c *fakeConn) ExecContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Result, error) {
	c.mu.Lock()
	if c.inTx {
		c.txStage++ // 事务内写入：先暂存
		c.mu.Unlock()
		return driver.RowsAffected(0), nil
	}
	c.mu.Unlock()
	atomic.AddInt64(&committed, 1) // 非事务写入：立刻落地
	return driver.RowsAffected(0), nil
}

func (t *fakeTx) Commit() error {
	t.c.mu.Lock()
	if t.c.inTx {
		atomic.AddInt64(&committed, t.c.txStage) // 提交时，暂存的写入才落地
		t.c.txStage = 0
		t.c.inTx = false
	}
	t.c.mu.Unlock()
	return nil
}

func (t *fakeTx) Rollback() error {
	t.c.mu.Lock()
	if t.c.inTx {
		t.c.txStage = 0 // 回滚：暂存的写入直接丢弃
		t.c.inTx = false
	}
	t.c.mu.Unlock()
	return nil
}
