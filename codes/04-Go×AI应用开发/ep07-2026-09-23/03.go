type OrderDecision struct {
	Approved bool    `json:"approved"` // 是否通过审批
	Reason   string  `json:"reason"`   // 审批理由
	Discount float64 `json:"discount"` // 折扣，区间 [0,1]
	Category string  `json:"category"` // standard / vip / risk
}

// Validate 是 Go 侧的最后一道闸：无论模型吐什么，都要过这一关。
func (d OrderDecision) Validate() error {
	if d.Reason == "" {
		return errors.New("reason 为空，模型没给理由")
	}
	if d.Discount < 0 || d.Discount > 1 {
		return fmt.Errorf("discount 超出 [0,1] 范围: %v", d.Discount)
	}
	switch d.Category {
	case "standard", "vip", "risk":
		return nil
	default:
		return fmt.Errorf("category 非法: %q", d.Category) // 枚举越界，真正的雷
	}
}
