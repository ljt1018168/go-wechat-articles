// ✅ 正确
var args struct{ City string `json:"city"` }
if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
	// 模型吐的 JSON 可能不合法/不完整，这里必须兜底
}
