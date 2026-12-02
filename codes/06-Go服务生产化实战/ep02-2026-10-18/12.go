func Default() Config {
	return Config{
		Env:      "dev",
		Addr:     "",              // 故意留空：留空会被 Validate 拦住
		Shutdown: 10 * time.Second,
		DB: DB{
			MaxOpen:  20,
			MaxIdle:  10,
			Timeout:  3 * time.Second,
			Required: true,
		},
	}
}
