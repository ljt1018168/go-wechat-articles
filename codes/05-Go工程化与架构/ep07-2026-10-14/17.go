srv := httptest.NewServer(promhttp.HandlerFor(reg, promhttp.HandlerOpts{
	EnableOpenMetrics: true,
}))
req.Header.Set("Accept", "application/openmetrics-text; version=1.0.0; charset=utf-8")
