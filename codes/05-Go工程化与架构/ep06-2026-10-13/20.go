_ = grpc.SetHeader(ctx, metadata.Pairs("x-service-version", "order-svc/v1.2.3"))
grpc.SetTrailer(ctx, metadata.Pairs("orders-in-memory", strconv.Itoa(s.Count())))
