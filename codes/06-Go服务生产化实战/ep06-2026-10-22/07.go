type Deliverer struct {
	Client      *http.Client
	Timeout     time.Duration
	Concurrency int
	Logger      *slog.Logger

	slots chan struct{}

	mu       sync.Mutex
	failures map[string]int       // endpoint -> 连续失败次数
	openTill map[string]time.Time // endpoint -> 熔断恢复时间
}

func (d *Deliverer) Send(ctx context.Context, dl Delivery) error {
	var lastErr error
	for attempt := 1; attempt <= dl.MaxAttempt; attempt++ {
		if d.tripped(dl.Endpoint.ID) {
			return fmt.Errorf("endpoint %s 熔断中", dl.Endpoint.ID)
		}
		select { // 全局并发闸门，同时也是背压
		case d.slots <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}

		start := time.Now()
		err := d.once(ctx, dl)
		elapsed := time.Since(start)
		<-d.slots

		d.Logger.Info("delivery",
			"delivery_id", dl.ID, "endpoint", dl.Endpoint.ID,
			"attempt", attempt, "status", status(err), "dur_ms", elapsed.Milliseconds())
		if err == nil {
			d.record(dl.Endpoint.ID, true)
			return nil
		}
		lastErr = err
		d.record(dl.Endpoint.ID, false) // 连续 3 次失败 -> 熔断 30 秒
		if _, fatal := err.(stopErr); fatal {
			return err // 4xx 不重试
		}
		if attempt == dl.MaxAttempt {
			break
		}
		base := time.Duration(math.Pow(2, float64(attempt-1))) * 100 * time.Millisecond
		sleep := time.Duration(mathrand.Int64N(int64(base))) + 50*time.Millisecond // full jitter
		select {
		case <-time.After(sleep):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return lastErr
}

func (d *Deliverer) once(ctx context.Context, dl Delivery) error {
	ts := time.Now().Unix()
	reqCtx, cancel := context.WithTimeout(ctx, d.Timeout)
	defer cancel()

	req, _ := http.NewRequestWithContext(reqCtx, http.MethodPost, dl.Endpoint.URL, bytes.NewReader(dl.Body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Id", dl.ID) // 接收方拿它去重，重投不变
	req.Header.Set("X-Webhook-Timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("X-Webhook-Signature", sign(ts, dl.Body))

	resp, err := d.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("status %d", resp.StatusCode) // 可重试
	}
	return stopErr{code: resp.StatusCode} // 4xx 进死信
}
