// 极简 singleflight：同一 key 在并发时只执行一次 fn，其余等待复用结果。
// 生产环境直接用 golang.org/x/sync/singleflight，它的 Do/DoChan/ForgetUnshared 更完整。
type call struct {
    wg  sync.WaitGroup
    val any
}
type Group struct {
    mu sync.Mutex
    m  map[string]*call
}

func NewGroup() *Group { return &Group{m: make(map[string]*call)} }

func (g *Group) Do(key string, fn func() any) any {
    g.mu.Lock()
    if c, ok := g.m[key]; ok { // 已经有同名调用在飞，直接等它
        g.mu.Unlock()
        c.wg.Wait()
        return c.val
    }
    c := &call{}
    c.wg.Add(1)
    g.m[key] = c
    g.mu.Unlock()

    v := fn() // 只有第一个到达的 goroutine 真正执行

    c.val = v
    c.wg.Done()
    g.mu.Lock()
    delete(g.m, key) // 用完即弃，下一次同名调用重新执行
    g.mu.Unlock()
    return v
}
