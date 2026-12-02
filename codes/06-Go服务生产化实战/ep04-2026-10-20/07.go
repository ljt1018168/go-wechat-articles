type Router struct {
	mu    sync.Mutex
	max   int
	lru   *list.List
	pools map[string]*poolEntry
}

func (r *Router) DB(tenant string) (*sql.DB, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.pools[tenant]; ok {
		r.lru.MoveToFront(e.elem)
		return e.db, nil
	}
	if len(r.pools) >= r.max { // 淘汰最久没用的
		if back := r.lru.Back(); back != nil {
			old := back.Value.(string)
			_ = r.pools[old].db.Close()
			r.lru.Remove(back)
			delete(r.pools, old)
		}
	}
	db, err := sql.Open("sqlite", dsn(tenantPath(tenant)))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	r.pools[tenant] = &poolEntry{db: db, elem: r.lru.PushFront(tenant)}
	return db, nil
}
