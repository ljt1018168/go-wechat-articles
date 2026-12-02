db.SetConnMaxLifetime(5 * time.Minute) // 小于你链路里最严格的空闲 kill 阈值
