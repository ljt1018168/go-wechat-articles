// 泄漏写法：200 次查询，故意不 Close
db := newDB(-1, -1, 0, 0)
for i := 0; i < 200; i++ {
    rows, _ := db.QueryContext(context.Background(), "SELECT 1")
    _ = rows // 忘了 Close
}
// Stats: Open=200 InUse=200 Idle=0   <- 池被吃满

// 正确写法
db2 := newDB(-1, -1, 0, 0)
for i := 0; i < 200; i++ {
    rows, _ := db2.QueryContext(context.Background(), "SELECT 1")
    rows.Close()
}
// Stats: Open=1 InUse=0 Idle=1   <- 全程复用同一条连接
