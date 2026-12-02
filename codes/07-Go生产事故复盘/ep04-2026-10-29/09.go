type ConnTracker struct {
	open  int64
	total int64
	max   int64
}

type trackedConn struct {
	net.Conn
	closeOnce sync.Once
	t         *ConnTracker
}

func (c *trackedConn) Close() error {
	err := c.Conn.Close()
	c.closeOnce.Do(func() { atomic.AddInt64(&c.t.open, -1) })
	return err
}

tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
	c, err := dialer.DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	atomic.AddInt64(&t.total, 1)
	cur := atomic.AddInt64(&t.open, 1)
	for {
		m := atomic.LoadInt64(&t.max)
		if cur <= m || atomic.CompareAndSwapInt64(&t.max, m, cur) {
			break
		}
	}
	return &trackedConn{Conn: c, t: t}, nil
}
