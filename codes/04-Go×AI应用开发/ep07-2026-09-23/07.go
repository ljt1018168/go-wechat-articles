type lenientDecision struct {
	Approved bool            `json:"approved"`
	Reason   string          `json:"reason"`
	Discount json.RawMessage `json:"discount"` // 先原样接住，不急着决定类型
	Category string          `json:"category"`
}
