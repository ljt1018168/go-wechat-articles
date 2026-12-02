// ❌ 错误写法：cur 复用，tool_calls 会残留
var cur struct {
	Choices []choice `json:"choices"`
}
for sc.Scan() {
	data := ... // 每个 SSE 事件
	json.Unmarshal([]byte(data), &cur)
	for _, ch := range cur.Choices {
		calls = append(calls, ch.Delta.ToolCalls...)
	}
}
