// store 插入订单并按 FIFO 淘汰，调用方需持有 s.mu。
func (s *Service) store(o *orderv1.Order) {
	if s.maxOrders > 0 {
		if old := s.ring[s.ringPos]; old != "" {
			delete(s.byID, old)
		}
		s.ring[s.ringPos] = o.GetOrderId()
		s.ringPos = (s.ringPos + 1) % s.maxOrders
	}
	s.byID[o.GetOrderId()] = o
}
