// Offer 只做一次非阻塞投递，调用方是生产请求的主路径。
func (m *mirror) Offer(body []byte) {
	select {
	case m.queue <- body:
	default:
		m.dropped.Add(1)
	}
}

func (m *mirror) Start(ctx context.Context) {
	for i := 0; i < m.workers; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case body := <-m.queue:
					req, err := http.NewRequestWithContext(ctx, "POST", m.target, bytes.NewReader(body))
					if err != nil {
						continue
					}
					req.Header.Set("X-Shadow", "1")
					resp, err := m.client.Do(req)
					if err == nil {
						resp.Body.Close()
						m.sent.Add(1)
					}
				}
			}
		}()
	}
}
