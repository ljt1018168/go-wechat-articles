func exp3(useDelayDelete bool) int {
    const R = 3000
    const key = "balance"
    stale := 0
    for i := 0; i < R; i++ {
        c := NewCache(); d := NewDB()
        d.Set(key, 0); c.Del(key) // 初始 0，缓存空
        var wg sync.WaitGroup
        wg.Add(2)
        go func() { // reader: miss -> 查DB -> 回填缓存
            defer wg.Done()
            if _, ok := c.Get(key); !ok {
                time.Sleep(time.Duration(rand.Intn(80)) * time.Microsecond)
                v := d.Get(key)
                time.Sleep(time.Duration(rand.Intn(80)) * time.Microsecond)
                c.Set(key, v)
            }
        }()
        go func() { // writer: 更新DB为1 -> 删缓存
            defer wg.Done()
            time.Sleep(time.Duration(rand.Intn(80)) * time.Microsecond)
            d.Set(key, 1)
            c.Del(key)
            if useDelayDelete { // 延迟双删：过一会儿再删一次
                go func() { time.Sleep(300 * time.Microsecond); c.Del(key) }()
            }
        }()
        wg.Wait()
        time.Sleep(400 * time.Microsecond) // 统一在 +400µs 后检查最终一致性
        cv, cok := c.Get(key)
        dv := d.Get(key)
        if cok && cv != dv {
            stale++
        }
    }
    return stale
}
