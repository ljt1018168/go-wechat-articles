// 错误 1：抓 profile 时间太短
go tool pprof http://localhost:6060/debug/pprof/profile   //    默认 30s，别 Ctrl-C 提前结束

// 错误 2：以为 profile 能定位「慢请求」
// CPU profile 是「这段时间所有 CPU 时间的汇总」，不是「某一次请求的耗时」。
// 要追单次请求的卡顿，得上 execution trace。

// 错误 3：线上 stripped 二进制用 list 看源码，看到空
//   需保证构建时保留了符号；发布版若用 -ldflags="-s -w" 剥离，list/web 源码视图就没了。
