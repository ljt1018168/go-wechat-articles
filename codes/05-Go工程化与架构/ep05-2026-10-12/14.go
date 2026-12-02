opts := []fx.Option{
	fx.Provide(
		domain.LoadConfig,
		domain.NewLogger,
		fx.Annotate(domain.NewUserRepo, fx.As(new(domain.UserRepo))),
		domain.OpenDB,
		domain.NewCache,
		domain.NewOrderService,
		domain.NewServer,
		domain.NewBroker,
	),
	fx.Invoke(registerHooks),
}
app := fx.New(opts...)
app.Run()   // 阻塞，收到 SIGINT/SIGTERM 后跑 OnStop 再退出
