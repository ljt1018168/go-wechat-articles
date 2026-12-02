func GetUser(ctx context.Context, id int64) (*User, error) {
    key := fmt.Sprintf("user:%d", id)

    // 1) 先查缓存
    if s, err := redis.Get(ctx, key).Result(); err == nil {
        return decode(s), nil
    }
    // 2) 缓存 miss：用 singleflight 合并并发回源，避免击穿
    v, err, _ := g.Do(key, func() (any, error) {
        u, e := db.QueryRowContext(ctx, "SELECT ... WHERE id=?", id).Scan(...)
        if e == sql.ErrNoRows {
            // 3) 穿透防护：查不到也写个空标记，带短 TTL
            redis.Set(ctx, key, nullMark, 60*time.Second)
            return nil, nil
        }
        if e != nil {
            return nil, e
        }
        redis.Set(ctx, key, encode(u), 5*time.Minute) // TTL 兜底
        return u, nil
    })
    return v.(*User), err
}

func UpdateUser(ctx context.Context, u *User) error {
    // 写路径：先更新 DB，再删缓存（Cache-Aside 标准顺序）
    if err := db.ExecContext(ctx, "UPDATE ...").Err(); err != nil {
        return err
    }
    if err := redis.Del(ctx, fmt.Sprintf("user:%d", u.ID)).Err(); err != nil {
        // 删缓存失败：扔进重试队列 / 异步重试，别让失败静默丢
        retryDelete(fmt.Sprintf("user:%d", u.ID))
    }
    // 可选：延迟双删，进一步压缩不一致窗口
    go func() {
        time.Sleep(300 * time.Millisecond)
        redis.Del(ctx, fmt.Sprintf("user:%d", u.ID))
    }()
    return nil
}
