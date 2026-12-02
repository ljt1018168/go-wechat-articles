// otel/sdk@v1.47.0/trace/sampling.go:73
func (ts traceIDRatioSampler) ShouldSample(p SamplingParameters) SamplingResult {
	state := trace.SpanContextFromContext(p.ParentContext).TraceState()
	x := binary.BigEndian.Uint64(p.TraceID[8:16]) >> 1
	if x < ts.traceIDUpperBound {
		return SamplingResult{Decision: RecordAndSample, Tracestate: state}
	}
	return SamplingResult{Decision: Drop, Tracestate: state}
}
