// PlaceMono 单体版：一个事务里搞定订单、库存、支付。
func (s *Store) PlaceMono(ctx context.Context, req PlaceReq) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	orderID := newID("ord")
	if err := insertOrder(ctx, tx, orderID, req.IdemKey, req.SKU, req.Qty, req.Amount, "created"); err != nil {
		return "", err
	}
	if err := reserveInventory(ctx, tx, req.SKU, req.Qty); err != nil {
		return "", err
	}
	if req.FailPayment {
		// 直接返回错误，Rollback 会把上面两条一起撤掉。
		return "", ErrPaymentDeclined
	}
	if err := insertPayment(ctx, tx, newID("pay"), orderID, req.SKU, req.Amount, "paid"); err != nil {
		return "", err
	}
	if err := setOrderStatus(ctx, tx, orderID, "paid"); err != nil {
		return "", err
	}
	return orderID, tx.Commit()
}
