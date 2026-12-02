case sig := <-sigCh:
	logger.Info("shutdown signal received", "signal", sig.String())
	// 先把健康状态改成 NOT_SERVING，让探针把我们摘掉，再 GracefulStop。
	// 顺序反过来会掉请求。
	hs.SetServingStatus(serviceName, healthpb.HealthCheckResponse_NOT_SERVING)

	done := make(chan struct{})
	go func() { srv.GracefulStop(); close(done) }()
	select {
	case <-done:
		logger.Info("graceful stop done", "orders_in_memory", svc.Count())
	case <-time.After(10 * time.Second):
		logger.Warn("graceful stop timeout, forcing stop")
		srv.Stop()
	}
