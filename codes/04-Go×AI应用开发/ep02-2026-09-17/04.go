func newMockServer() *httptest.Server {
	var mu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		body, _ := io.ReadAll(r.Body)
		var req ChatRequest
		_ = json.Unmarshal(body, &req)

		hasTool := false
		lastUser := ""
		for _, m := range req.Messages {
			if m.Role == "tool" {
				hasTool = true
			}
			if m.Role == "user" && m.Content != nil {
				lastUser = *m.Content
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if hasTool {
			final := "巴黎 18°C 晴，东京 22°C 多云。已为你查到天气。"
			_ = json.NewEncoder(w).Encode(ChatResponse{
				Choices: []struct {
					Message      ChatMessage `json:"message"`
					FinishReason string      `json:"finish_reason"`
				}{{Message: ChatMessage{Role: "assistant", Content: &final}, FinishReason: "stop"}},
			})
			return
		}

		// 第一轮：根据提问里的城市决定返回几个 tool_calls（并行演示）
		cityAliases := map[string]string{
			"paris": "Paris", "巴黎": "Paris",
			"tokyo": "Tokyo", "东京": "Tokyo",
		}
		lower := strings.ToLower(lastUser)
		seen := map[string]bool{}
		cities := []string{}
		for alias, canonical := range cityAliases {
			if strings.Contains(lower, alias) && !seen[canonical] {
				seen[canonical] = true
				cities = append(cities, canonical)
			}
		}
		if len(cities) == 0 {
			cities = []string{"Paris"}
		}

		tcs := make([]ToolCall, 0, len(cities))
		for i, c := range cities {
			var tc ToolCall
			tc.ID = fmt.Sprintf("call_%d", i+1)
			tc.Type = "function"
			tc.Function.Name = "get_weather"
			tc.Function.Arguments = fmt.Sprintf(`{"city":"%s"}`, c) // 字符串！
			tcs = append(tcs, tc)
		}
		assistant := ChatMessage{Role: "assistant", ToolCalls: tcs}
		_ = json.NewEncoder(w).Encode(ChatResponse{
			Choices: []struct {
				Message      ChatMessage `json:"message"`
				FinishReason string      `json:"finish_reason"`
			}{{Message: assistant, FinishReason: "tool_calls"}},
		})
	}))
}
