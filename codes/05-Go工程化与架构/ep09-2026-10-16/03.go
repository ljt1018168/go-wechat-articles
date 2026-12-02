// PlaceRaw 微服务版：写订单 → 扣库存 → 收款，三段各自提交，中间不处理失败。
func (o *Orchestrator) PlaceRaw(ctx context.Context, req PlaceReq) (Result, error) {
	orderID, err := o.order.CreateOrder(ctx, req)          // 本地提交，落库
	if err != nil {
		return Result{}, err
	}
	if err := o.post(ctx, o.peers.Inventory, "/api/reserve", req, nil); err != nil {
		return Result{OrderID: orderID}, err               // 库存没扣到，订单已经在了
	}
	err = o.post(ctx, o.peers.Payment, "/api/charge",
		chargeReq{OrderID: orderID, SKU: req.SKU, Amount: req.Amount, Decline: req.FailPayment}, nil)
	if err != nil {
		return Result{OrderID: orderID}, err               // 钱没收到，库存已经扣了
	}
	return Result{OrderID: orderID}, o.order.MarkPaid(ctx, orderID)
}
