// 需要 import：context / net / net/http / net/http/httptrace / sync/atomic / time
var dials, reused int64

tr := http.DefaultTransport.(*http.Transport).Clone()
tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
	atomic.AddInt64(&dials, 1)
	return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, network, addr)
}
client := &http.Client{Transport: tr}

req, _ := http.NewRequest(http.MethodGet, url, nil)
trace := &httptrace.ClientTrace{
	GotConn: func(info httptrace.GotConnInfo) {
		if info.Reused {
			atomic.AddInt64(&reused, 1)
		}
	},
}
resp, err := client.Do(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
