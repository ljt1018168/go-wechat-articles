// Locker 基于单实例 Redis 的分布式锁。value 必须是全局唯一 token，
// 释放时用 Lua 原子校验「只删自己的锁」。
type Locker struct {
	rc  *respConn // 极简 RESP 客户端，仅实现本文需要的命令
	key string
	ttl time.Duration
}

// TryLock 尝试获取锁。成功返回 (token, true)；锁被占返回 (_, false)。
func (l *Locker) TryLock() (string, bool, error) {
	token := genToken() // 16 字节密码学随机，转 hex
	ms := strconv.Itoa(int(l.ttl.Milliseconds()))
	// SET key token NX PX ms：原子地「不存在才设 + 设过期」
	kind, _, isNil, err := l.rc.exec("SET", l.key, token, "NX", "PX", ms)
	if err != nil {
		return "", false, err
	}
	if isNil { // key 已存在，SET NX 不覆盖 -> 没抢到
		return "", false, nil
	}
	return token, true, nil
}

// 释放锁的 Lua 脚本：只有 value 等于自己的 token 才删除。
// 这步必须走 Lua，因为「先 GET 判断再 DEL」不是原子的，会误删别人的锁。
const releaseScript = `if redis.call('get', KEYS[1]) == ARGV[1] then return redis.call('del', KEYS[1]) else return 0 end`

func (l *Locker) Unlock(token string) (bool, error) {
	kind, val, _, err := l.rc.exec("EVAL", releaseScript, "1", l.key, token)
	if err != nil {
		return false, err
	}
	if kind == ':' {
		n, _ := strconv.Atoi(val)
		return n == 1, nil // 1=删掉了自己的锁，0=锁已不是我的（被过期或被人覆盖）
	}
	return false, nil
}
