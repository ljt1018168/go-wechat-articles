// 生产建议：直接用 redsync，不要手搓。下面是其心智模型对应的 go-redis 写法。
func acquire(rdb *redis.Client, key string, ttl time.Duration) (string, func() error, error) {
	token := genToken()
	ok, err := rdb.SetNX(ctx, key, token, ttl).Result()
	if err != nil || !ok {
		return "", nil, err // 没抢到
	}
	release := func() error {
		// 用 Lua 只删自己的锁，避免误删他人
		script := redis.NewScript(`if redis.call('get', KEYS[1]) == ARGV[1] then return redis.call('del', KEYS[1]) else return 0 end`)
		return script.Run(ctx, rdb, []string{key}, token).Err()
	}
	return token, release, nil
}
