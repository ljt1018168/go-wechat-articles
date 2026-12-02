func exp2(useNull bool) int64 {
    d := NewDB(); c := NewCache()
    missing := "user:ghost"
    const N = 1000
    for i := 0; i < N; i++ {
        if v, ok := c.Get(missing); ok {
            _ = v
            continue
        }
        v := d.Get(missing) // db 里也没有 -> 回源
        if useNull {
            c.Set(missing, v) // 把"查无此值"也缓存下来（生产记得带短 TTL）
        }
    }
    return atomic.LoadInt64(&d.hits)
}
