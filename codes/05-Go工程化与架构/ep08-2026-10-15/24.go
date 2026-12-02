	retryable := p.Retryable
	if retryable == nil {
		retryable = alwaysRetry // 包级变量，静态函数值
	}
