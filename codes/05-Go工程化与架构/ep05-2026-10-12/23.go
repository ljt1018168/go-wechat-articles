func ProvideOrderStore() *domain.Store[domain.OrderRow] {
	return domain.NewStore[domain.OrderRow]()
}
