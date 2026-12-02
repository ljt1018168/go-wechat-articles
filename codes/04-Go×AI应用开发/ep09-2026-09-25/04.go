// ✅ 正确写法：每个事件用全新结构体
for sc.Scan() {
	data := ... // 每个 SSE 事件
	var cur struct {
		Choices []choice `json:"choices"`
	}
	json.Unmarshal([]byte(data), &cur)
	...
}
