// Audit 是"对账"：从三个库里把事实捞出来对齐。
type Audit struct {
	Orders      int // orders 表行数
	PaidOrders  int // status=paid 的订单数
	Payments    int // payments 表行数
	ReservedQty int // seed 值减去当前 available，即净扣减量
	PaidQty     int // 已支付订单对应的商品件数
}

// DanglingOrders 是"写了订单但没有支付记录"的数量。
func (a Audit) DanglingOrders() int { return a.Orders - a.Payments }

// InventoryDrift 是库存净扣减与已支付件数之差。
// 单体事务下它必然是 0；微服务下它会随失败率出现。
func (a Audit) InventoryDrift() int { return a.ReservedQty - a.PaidQty }
