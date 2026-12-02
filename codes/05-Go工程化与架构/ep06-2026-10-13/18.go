st, ok := status.FromError(err)
if !ok {
	// 不是 gRPC 错误（比如序列化失败、context 错误）
	return
}
switch st.Code() {
case codes.NotFound:
	// 业务上能处理的分支
case codes.DeadlineExceeded:
	// 降级
default:
	// 当成不可恢复错误
}
fmt.Printf("code=%s(%d) message=%q details=%d\n", st.Code(), st.Code(), st.Message(), len(st.Proto().GetDetails()))
