mp := sdkmetric.NewMeterProvider(
	sdkmetric.WithReader(exp),
	sdkmetric.WithResource(lab.Resource("apiserver")),
	sdkmetric.WithView(sdkmetric.NewView(
		sdkmetric.Instrument{Name: "http.server.request.duration"},
		sdkmetric.Stream{AttributeFilter: func(kv attribute.KeyValue) bool {
			return kv.Key != "user.id"
		}},
	)),
)
