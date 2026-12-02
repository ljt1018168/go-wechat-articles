// 错误 1：写 heap profile 之前不 GC
pprof.WriteHeapProfile(f)   // ✗ 报告的是上一次 GC 时的状态
// 正确：
runtime.GC()                 // ✓ 先拿到最新统计
pprof.WriteHeapProfile(f)

// 错误 2：以为 alloc_space 是「当前内存占用」
// 它是「程序启动至今累计分配」，跑够久就是几十 GB，跟常驻内存没关系。

// 错误 3：拿抽样估算的 alloc_objects 去跟 benchmem 的 allocs/op 对账
// 默认 512KB 采样，两者对不上是正常的，不是 bug。

// 错误 4：在生产环境常开 memprofilerate=1
// 实测慢 31 倍。
