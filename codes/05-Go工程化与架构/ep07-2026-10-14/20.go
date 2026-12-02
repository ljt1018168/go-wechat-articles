func (bsp *batchSpanProcessor) enqueueDrop(ctx context.Context, sd sd ReadOnlySpan) bool {
	if !sd.SpanContext().IsSampled() {
		return false
	}
	select {
	case bsp.queue <- sd:
		return true
	default:
		bsp.dropped.Add(1)   // 只加了个内部计数
		if bsp.inst != nil {
			bsp.inst.ProcessedQueueFull(ctx, 1)
		}
	}
	return false
}
