// Prefer a free connection, if possible.
last := len(db.freeConn) - 1
if strategy == cachedOrNewConn && last >= 0 {
	conn := db.freeConn[last]
	db.freeConn = db.freeConn[:last]
	conn.inUse = true
	...
	return conn, nil
}

// Out of free connections or we were asked not to use one. If we're not
// allowed to open any more connections, make a request and wait.
if db.maxOpen > 0 && db.numOpen >= db.maxOpen {
	req := make(chan connRequest, 1)
	delHandle := db.connRequests.Add(req)
	db.waitCount++
	db.mu.Unlock()

	waitStart := nowFunc()

	// Timeout the connection request with the context.
	select {
	case <-ctx.Done():
		... // 删掉排队请求，返回 ctx.Err()
	case ret, ok := <-req:
		... // 拿到别人还回来的连接
	}
}
