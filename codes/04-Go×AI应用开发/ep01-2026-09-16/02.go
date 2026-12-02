// server: mock OpenAI 兼容 /v1/chat/completions（Go 1.23）
func handleChat(w http.ResponseWriter, r *http.Request) {
	fl := w.(http.Flusher) // 流式必须拿 Flusher，否则会被缓冲到结束
	w.Header().Set("Content-Type", "text/event-stream")

	for _, tk := range tokens { // tokens: 要下发的分片
		// 客户端断开时，服务端要及时停止生成
		select {
		case <-r.Context().Done():
			return
		case <-time.After(50 * time.Millisecond):
		}
		payload, _ := json.Marshal(chunkOf(tk))
		fmt.Fprintf(w, "data: %s\n\n", payload)
		fl.Flush() // 每个 chunk 立即推给客户端
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
	fl.Flush()
}
