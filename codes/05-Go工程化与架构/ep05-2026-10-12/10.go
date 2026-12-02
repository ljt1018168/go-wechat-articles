// A 组：关闭动作藏在方法里
var infraPlain = wire.NewSet(
	domain.LoadConfig, domain.NewLogger,
	domain.OpenDB,     // func(*Config) (*DB, error)
	domain.NewCache,   // func(*Config) *Cache
)

// B 组：关闭动作显式返回
var infraWithCleanup = wire.NewSet(
	domain.LoadConfig, domain.NewLogger,
	domain.OpenDBWithCleanup,   // func(*Config) (*DB, func(), error)
	domain.NewCacheWithCleanup, // func(*Config) (*Cache, func(), error)
)
