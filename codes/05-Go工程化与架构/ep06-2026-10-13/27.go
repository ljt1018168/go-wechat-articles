type countConn struct {
	net.Conn
	ep *endpoint
}

func (c *countConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.ep.respBytes.Add(int64(n))
	return n, err
}

func (c *countConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.ep.reqBytes.Add(int64(n))
	return n, err
}
