switch {
case err == nil:
	logger.Info("grpc ok", attrs...)
case status.Code(err) == codes.DeadlineExceeded || status.Code(err) == codes.Canceled:
	// 客户端超时/取消是常态，不该污染 error 级别日志和告警
	logger.Warn("grpc aborted", attrs...)
default:
	logger.Error("grpc failed", attrs...)
}
