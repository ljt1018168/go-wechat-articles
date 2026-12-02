func StreamRecovery(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("grpc stream panic", "method", info.FullMethod, "panic", r)
				err = status.Errorf(codes.Internal, "服务内部错误")
			}
		}()
		return handler(srv, ss)
	}
}
