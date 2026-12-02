type Cache struct {
    mu sync.RWMutex
    m  map[string]any
}
func NewCache() *Cache { return &Cache{m: make(map[string]any)} }
func (c *Cache) Get(k string) (any, bool) {
    c.mu.RLock(); defer c.mu.RUnlock()
    v, ok := c.m[k]; return v, ok
}
func (c *Cache) Set(k string, v any) { c.mu.Lock(); c.m[k] = v; c.mu.Unlock() }
func (c *Cache) Del(k string)        { c.mu.Lock(); delete(c.m, k); c.mu.Unlock() }

type DB struct {
    mu   sync.RWMutex
    data map[string]int
    hits int64 // 回源次数，原子自增
}
func NewDB() *DB { return &DB{data: map[string]int{"user:1": 1, "user:2": 2}} }
func (d *DB) Get(k string) int {
    atomic.AddInt64(&d.hits, 1)
    d.mu.RLock(); defer d.mu.RUnlock()
    return d.data[k]
}
func (d *DB) Set(k string, v int) { d.mu.Lock(); d.data[k] = v; d.mu.Unlock() }
