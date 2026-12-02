func (c Config) Validate() error {
	var errs []error
	if c.Addr == "" {
		errs = append(errs, errors.New("HTTP_ADDR 为空：留空会让 net/http 去监听 :80"))
	}
	if port := c.Addr[strings.LastIndex(c.Addr, ":")+1:]; port == "0" {
		errs = append(errs, errors.New("HTTP_ADDR 端口是 0：内核会随机分配，服务起来了但没人找得到"))
	}
	if c.DB.MaxOpen <= 0 {
		errs = append(errs, fmt.Errorf("DB_MAX_OPEN=%d：database/sql 里 <=0 表示不限制连接", c.DB.MaxOpen))
	}
	if c.Shutdown <= 0 {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT=%v：<=0 等于不等待", c.Shutdown))
	}
	// ...
	return errors.Join(errs...)
}
