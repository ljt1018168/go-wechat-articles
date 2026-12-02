if v, ok := os.LookupEnv("SHUTDOWN_TIMEOUT"); ok {
	d, err := time.ParseDuration(v)
	if err != nil {
		// 光说"不是时长"没用，运维得知道该写什么
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT=%q 不是时长，需要类似 10s 的写法", v))
	}
	c.Shutdown = d
}
