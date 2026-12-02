srv := grpc.NewServer(
	grpc.ChainUnaryInterceptor(mw.Recovery(logger), mw.Timeout(2*time.Second), mw.Logging(logger)),
	grpc.ChainStreamInterceptor(mw.StreamRecovery(logger)),
	grpc.MaxRecvMsgSize(*maxRecvMB*1024*1024),
)
orderv1.RegisterOrderServiceServer(srv, svc)

// K8s 的 liveness/readiness probe 探的就是这个
hs := health.NewServer()
hs.SetServingStatus("order.v1.OrderService", healthpb.HealthCheckResponse_SERVING)
healthpb.RegisterHealthServer(srv, hs)

// 反射：让 grpcurl 在没有 .proto 的情况下也能调你的服务
reflection.Register(srv)
