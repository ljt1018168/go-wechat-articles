type config struct {
    Timeout time.Duration
    Retries int
    // ... 所有字段必须来自同一份快照
}

var current atomic.Pointer[config]

func snapshot() *config { return current.Load() }        // 读，1.6ns
func apply(c *config)   { current.Store(c) }             // 写：整块替换
