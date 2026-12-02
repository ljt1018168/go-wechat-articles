func emit(l *slog.Logger, i int) {
	l.Info("order settled",
		"tenant_id", "t_00042",
		"order_id", "o_88213",
		"amount_cents", 19900+i,
		"status", "settled",
		"latency_ms", 12+i%7,
	)
}
