upTP := sdktrace.NewTracerProvider(
	sdktrace.WithResource(lab.Resource("upstream")),
	sdktrace.WithSampler(sdktrace.AlwaysSample()),
)
defer upTP.Shutdown(ctx)
otel.SetTracerProvider(upTP)
otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
	propagation.TraceContext{}, propagation.Baggage{}))

upTracer := upTP.Tracer("upstream")
instT := otelhttp.NewTransport(http.DefaultTransport)

cctx, span := upTracer.Start(ctx, "up")
defer span.End()
req, _ := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
resp, _ := instT.RoundTrip(req)
