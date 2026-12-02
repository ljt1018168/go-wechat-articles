func postChat(base string, req ChatRequest) ChatResponse {
	b, _ := json.Marshal(req)
	resp, err := http.Post(base+"/v1/chat/completions", "application/json", bytes.NewReader(b))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var out ChatResponse
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func runAgent(base, userMsg string) {
	messages := []ChatMessage{{Role: "user", Content: &userMsg}}

	tools := []Tool{{Type: "function"}}
	tools[0].Function.Name = "get_weather"
	tools[0].Function.Description = "查询某城市的天气"
	tools[0].Function.Parameters = map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"city": map[string]any{"type": "string"}},
		"required":             []string{"city"},
		"additionalProperties": false,
	}

	for turn := 0; turn < 5; turn++ {
		resp := postChat(base, ChatRequest{Model: "mock", Messages: messages, Tools: tools})
		msg := resp.Choices[0].Message
		messages = append(messages, msg) // 把 assistant（含 tool_calls）原样加回去

		if len(msg.ToolCalls) == 0 {
			fmt.Printf("💬 最终回答: %s\n", *msg.Content)
			return
		}
		for _, tc := range msg.ToolCalls {
			var args struct{ City string `json:"city"` }
			_ = json.Unmarshal([]byte(tc.Function.Arguments), &args) // 字符串 → 结构体
			result := get_weather(args.City)
			messages = append(messages, ChatMessage{
				Role: "tool", ToolCallID: tc.ID, Content: &result, // 回传必须带 tool_call_id
			})
		}
	}
}
