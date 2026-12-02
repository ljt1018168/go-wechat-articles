	// 先摘流量：上游的健康检查有自己的探测周期，不等它就会把请求打到已经关门的进程上。
	s.ready.Store(false)
	if s.drain > 0 {
		s.log.Info("draining", "wait_ms", s.drain.Milliseconds())
		time.Sleep(s.drain)
	}
	// 再关连接：Shutdown 会先关闭监听套接字，然后等在途请求自己跑完。
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.srv.Shutdown(shutdownCtx); err != nil {
		s.log.Error("graceful stop failed", "err", err)
		return err
	}
	s.log.Info("graceful stop done", "cost_ms", time.Since(start).Milliseconds())
