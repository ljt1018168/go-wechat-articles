// LockWithWatchdog：加锁成功后，后台 goroutine 每 ttl/3 续一次期，
// 保证业务没跑完锁不会提前过期。
func (l *Locker) LockWithWatchdog() (string, *guard, bool, error) {
	token, ok, err := l.TryLock()
	if !ok || err != nil {
		return "", nil, ok, err
	}
	g := &guard{l: l, token: token, stop: make(chan struct{})}
	go func() {
		ticker := time.NewTicker(l.ttl / 3)
		defer ticker.Stop()
		for {
			select {
			case <-g.stop:
				return
			case <-ticker.C:
				l.rc.exec("PEXPIRE", l.key, strconv.Itoa(int(l.ttl.Milliseconds())))
			}
		}
	}()
	return token, g, true, nil
}

func (g *guard) Release() error {
	close(g.stop)            // 停掉续期
	_, err := g.l.Unlock(g.token) // Lua 校验 token 后删除
	return err
}
