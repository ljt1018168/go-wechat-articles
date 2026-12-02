obey := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    select {
    case <-time.After(2 * time.Second):
        w.Write([]byte("done"))
    case <-r.Context().Done():
        w.Write([]byte("aborted: " + r.Context().Err().Error()))
    }
})
