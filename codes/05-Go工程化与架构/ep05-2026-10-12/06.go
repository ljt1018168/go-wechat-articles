func InitializeApp() (*domain.App, func(), error) {
	config := domain.LoadConfig()
	db, err := domain.OpenDB(config)
	if err != nil {
		return nil, nil, err
	}
	logger := domain.NewLogger(config)
	pgRepo := domain.NewUserRepo(db, logger)
	orderService := domain.NewOrderService(pgRepo, logger)
	cache := domain.NewCache(config)
	server := domain.NewServer(config, orderService, cache, logger)
	broker, err := domain.NewBroker(config)
	if err != nil {
		return nil, nil, err
	}
	app := &domain.App{
		Server:  server,
		Service: orderService,
		Broker:  broker,
	}
	return app, func() {
	}, nil
}
