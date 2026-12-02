cache, cleanup2, err := domain.NewCacheWithCleanup(config)
if err != nil {
	cleanup()          // <- 前面 DB 已经建好了，这里替你还回去
	return nil, nil, err
}
server := domain.NewServer(config, orderService, cache, logger)
broker, err := domain.NewBroker(config)
if err != nil {
	cleanup2()         // <- 逆序，先还 Cache
	cleanup()          // <- 再还 DB
	return nil, nil, err
}
