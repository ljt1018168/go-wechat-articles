type Migration struct {
	Version int
	Name    string
	SQL     string
	// 幂等前置检查：返回 true 表示已经生效，可以跳过 DDL
	Applied func(db *sql.DB) (bool, error)
}

func RunShard(meta, db *sql.DB, shard string, ms []Migration, failAt string) error {
	for _, m := range ms {
		var n int
		if err := meta.QueryRow(
			`SELECT COUNT(*) FROM schema_migrations WHERE shard=? AND version=?`,
			shard, m.Version).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue // 控制面说做过，跳过
		}
		done, err := m.Applied(db) // 控制面没记录，但 DDL 可能上次已经成功了
		if err != nil {
			return err
		}
		if !done {
			if _, err := db.Exec(m.SQL); err != nil {
				return fmt.Errorf("%s v%d: %w", shard, m.Version, err)
			}
		}
		if shard == failAt {
			return fmt.Errorf("模拟失败：%s 的 DDL 完成，控制面写入前被杀", shard)
		}
		// 这条 INSERT 和上面的 DDL 永远不可能在同一个事务里
		if _, err := meta.Exec(
			`INSERT OR IGNORE INTO schema_migrations(shard, version, applied_at)
			 VALUES(?,?,datetime('now'))`, shard, m.Version); err != nil {
			return err
		}
	}
	return nil
}
