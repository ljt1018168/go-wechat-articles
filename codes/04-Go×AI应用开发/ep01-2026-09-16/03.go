// streamChat: 消费 SSE 流，逐事件解析（Go 1.23）
func streamChat(ctx context.Context, url string, maxToken int) (string, int, time.Duration, error) {
	start := time.Now() // TTFT 要从发起请求前开始算，后面细说这个坑

	req, _ := http.NewRequestWithContext(ctx, "POST", url,
		strings.NewReader(`{"model":"test","stream":true}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()

	sc := bufio.NewScanner(resp.Body)
	if maxToken > 0 { // 显式扩容，先记住有这回事，EXP2 讲为什么
		sc.Buffer(make([]byte, 0, 64*1024), maxToken)
	}

	var sb strings.Builder
	events := 0
	var ttft time.Duration

	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue // SSE 允许注释行和其他字段行，跳过
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}
		var ch chunk
		if err := json.Unmarshal([]byte(data), &ch); err != nil {
			return sb.String(), events, ttft, fmt.Errorf("decode chunk: %w", err)
		}
		if len(ch.Choices) > 0 && ttft == 0 {
			ttft = time.Since(start) // 首 token 延迟
		}
		if len(ch.Choices) > 0 {
			sb.WriteString(ch.Choices[0].Delta.Content)
		}
		events++
	}
	return sb.String(), events, ttft, sc.Err()
}
