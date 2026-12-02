type ctxKey string
const requestIDKey ctxKey = "rid"

func requestID() Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            id := fmt.Sprintf("%d", time.Now().UnixNano())
            ctx := context.WithValue(r.Context(), requestIDKey, id)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
