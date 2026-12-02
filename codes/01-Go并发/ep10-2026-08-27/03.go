	// 风控 5ms 失败，其余 200ms 还在飞
	fastFail := []struct {
		name string
		d    time.Duration
		fail bool
	}{
		{"库存校验", 200 * time.Millisecond, false},
		{"优惠券核销", 200 * time.Millisecond, false},
		{"风控检查", 5 * time.Millisecond, true}, // 5ms 即失败
		{"推荐服务", 200 * time.Millisecond, false},
	}
