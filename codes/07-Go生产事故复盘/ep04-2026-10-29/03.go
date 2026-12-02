// /usr/local/go/src/net/http/transport.go:2325
select {
case bodyEOF := <-waitForBodyRead:
	alive = alive &&
		bodyEOF &&
		!pc.sawEOF &&
		pc.wroteRequest() &&
		tryPutIdleConn(rc.treq)
	if bodyEOF {
		eofc <- struct{}{}
	}
case <-rc.treq.ctx.Done():
	alive = false
	pc.cancelRequest(context.Cause(rc.treq.ctx))
case <-pc.closech:
	alive = false
}
