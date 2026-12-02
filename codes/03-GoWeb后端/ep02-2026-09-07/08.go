type statusRecorder struct {
    http.ResponseWriter
    status      int
    written     int64
    wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
    if r.wroteHeader {
        return
    }
    r.status = code
    r.wroteHeader = true
    r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
    if !r.wroteHeader {
        r.status = http.StatusOK // 没显式调 WriteHeader 时，第一次 Write 隐式 200
        r.wroteHeader = true
    }
    n, err := r.ResponseWriter.Write(b)
    r.written += int64(n)
    return n, err
}
