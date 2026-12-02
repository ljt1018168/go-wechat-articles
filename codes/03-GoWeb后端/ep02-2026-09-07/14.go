slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    time.Sleep(2 * time.Second)
    w.Write([]byte("done"))
})
h := http.TimeoutHandler(slow, 120*time.Millisecond, "请求处理超时")
