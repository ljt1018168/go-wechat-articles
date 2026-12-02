// errRecorder 收集报错，不让测试进程挂掉
type errRecorder struct{ errs []string }

func (r *errRecorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}
func (r *errRecorder) Fatalf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}
func (r *errRecorder) FailNow() {}
func (r *errRecorder) Logf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}
