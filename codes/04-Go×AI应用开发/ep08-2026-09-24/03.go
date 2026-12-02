func (c *Client) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	c.gate <- struct{}{} // 并发闸门，先占个槽
	defer func() { <-c.gate }()

	c.metrics.recordRequest()
	var lastResp *http.Response
	var lastErr error
	start := time.Now()
	traceID := newTraceID()
	honoredRA := false

	for attempt := 0; attempt < c.maxAttempts; attempt++ {
		if attempt > 0 {
			c.metrics.addRetry()
			if !honoredRA { // 如果上一轮已经照 Retry-After 睡过了，这轮不再叠加退避
				delay := c.backoff(attempt)
				c.log.Warn("retry", "trace_id", traceID, "attempt", attempt+1,
					"delay_ms", delay.Milliseconds(), "reason", reasonOf(lastResp, lastErr))
				select {
				case <-time.After(delay):
				case <-ctx.Done():
					return ChatResponse{}, ctx.Err()
				}
			}
		}
		honoredRA = false

		if err := c.limiter.Wait(ctx); err != nil { // 每次尝试都过限流
			return ChatResponse{}, err
		}

		resp, err := c.doOnce(ctx, req)
		if err != nil {
			lastErr = err
			lastResp = nil
			c.log.Error("request error", "trace_id", traceID, "attempt", attempt+1, "err", err.Error())
			if time.Since(start) > c.maxElapsed {
				return ChatResponse{}, fmt.Errorf("retry budget exhausted: %w", err)
			}
			continue
		}
		lastResp = resp

		if resp.StatusCode == http.StatusOK {
			var cr ChatResponse
			_ = json.NewDecoder(resp.Body).Decode(&cr)
			resp.Body.Close()
			c.metrics.recordSuccess(cr.Usage.PromptTokens, cr.Usage.CompletionTokens)
			return cr, nil
		}

		resp.Body.Close()
		if !shouldRetry(resp.StatusCode) { // 不可重试：立刻报错，绝不恋战
			return ChatResponse{}, fmt.Errorf("non-retryable status %d", resp.StatusCode)
		}

		if ra := resp.Header.Get("Retry-After"); ra != "" { // 429：优先照 Retry-After 睡
			if secs, perr := strconv.Atoi(ra); perr == nil && secs >= 0 {
				select {
				case <-time.After(time.Duration(secs) * time.Second):
				case <-ctx.Done():
					return ChatResponse{}, ctx.Err()
				}
				honoredRA = true
				lastErr = fmt.Errorf("status 429")
				if time.Since(start) > c.maxElapsed {
					return ChatResponse{}, fmt.Errorf("retry budget exhausted: %w", lastErr)
				}
				continue
			}
		}

		lastErr = fmt.Errorf("status %d", resp.StatusCode)
		if time.Since(start) > c.maxElapsed {
			return ChatResponse{}, fmt.Errorf("retry budget exhausted: %w", lastErr)
		}
	}
	return ChatResponse{}, fmt.Errorf("exhausted %d attempts: %w", c.maxAttempts, lastErr)
}
