ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
defer cancel()
_, err := cli.CreateOrder(ctx, &orderv1.CreateOrderRequest{UserId: "slow", Items: items})
