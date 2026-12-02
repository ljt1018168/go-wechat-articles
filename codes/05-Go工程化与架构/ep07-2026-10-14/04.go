func record(w http.ResponseWriter, r *http.Request) {
	tp := r.Header.Get("traceparent")   // HTTP 层收到了什么
	sc := trace.SpanContextFromContext(r.Context()) // 我自己的 span 是什么
	fmt.Println("header:", tp, "my trace:", sc.TraceID())
}
