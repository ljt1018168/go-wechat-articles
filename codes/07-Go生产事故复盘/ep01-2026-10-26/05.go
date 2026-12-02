// TickerHub 用一个 ticker 服务所有订阅者，避免每个模块自己 New 一个。
type TickerHub struct {
	period time.Duration
	mu     sync.RWMutex
	subs   map[chan time.Time]struct{}
}

func NewTickerHub(period time.Duration) *TickerHub {
	return &TickerHub{period: period, subs: make(map[chan time.Time]struct{})}
}

// Subscribe 返回只读 tick channel；ctx 结束时自动退订，调用方不用记着清理。
func (h *TickerHub) Subscribe(ctx context.Context) <-chan time.Time {
	ch := make(chan time.Time, 1) // 缓冲 1：慢订阅者不拖累扇出
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	go func() {
		<-ctx.Done()
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}()
	return ch
}

func (h *TickerHub) Run(ctx context.Context) {
	t := time.NewTicker(h.period)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			h.mu.RLock()
			for ch := range h.subs {
				select {
				case ch <- now:
				default: // 上一拍还没消费完就丢，绝不让某个慢订阅者卡住扇出
				}
			}
			h.mu.RUnlock()
		}
	}
}
