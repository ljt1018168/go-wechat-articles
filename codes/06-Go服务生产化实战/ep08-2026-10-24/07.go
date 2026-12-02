// 反例：label 里带订单号，1000 QPS 一分钟就是 6 万条 series
ordersTotal.WithLabelValues("tenant_a", "o_88213").Inc()

// 正例：label 只放低基数维度，高基数信息进 trace / 日志
ordersTotal.WithLabelValues("tenant_a", "settled").Inc()
span.SetAttributes(attribute.String("order.id", "o_88213"))
