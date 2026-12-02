# CPU profile
go test -run=^$ -bench=BenchmarkAggregateNaive -cpuprofile=cpu_naive.prof -benchtime=3s
go tool pprof -top cpu_naive.prof

# 内存分配 profile（看谁在分配）
go test -run=^$ -bench=BenchmarkAggregateNaive -memprofile=mem_naive.prof -benchtime=3s
go tool pprof -alloc_space -top mem_naive.prof
