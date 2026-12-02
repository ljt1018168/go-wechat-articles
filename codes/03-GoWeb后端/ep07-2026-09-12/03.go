func exp1() {
    const N = 1000
    key := "hot:product:123"
    simLoad := func(d *DB) int { // 模拟一次 DB 查询 ~2ms：正是这段耗时撑开了击穿窗口
        time.Sleep(2 * time.Millisecond)
        return d.Get(key)
    }
    run := func(useSF bool) int64 {
        c := NewCache(); d := NewDB(); g := NewGroup()
        var begin, wg sync.WaitGroup
        begin.Add(1)
        var spawned sync.WaitGroup
        spawned.Add(N)
        for i := 0; i < N; i++ {
            wg.Add(1)
            go func() {
                spawned.Done()
                begin.Wait() // 全部就位后同时放行，稳定复现"同时 miss"
                defer wg.Done()
                if _, ok := c.Get(key); !ok {
                    var v any
                    if useSF {
                        v = g.Do(key, func() any { return simLoad(d) })
                    } else {
                        v = simLoad(d)
                    }
                    c.Set(key, v)
                }
            }()
        }
        spawned.Wait()
        begin.Done()
        wg.Wait()
        return atomic.LoadInt64(&d.hits)
    }
    without := run(false)
    with := run(true)
    fmt.Printf("无 singleflight -> DB 回源 %d 次\n", without)
    fmt.Printf("有 singleflight -> DB 回源 %d 次\n", with)
}
