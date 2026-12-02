$ GOMAXPROCS=1 go test -bench=BenchmarkParallel -benchmem -benchtime=1000x
BenchmarkParallel      1000   71810 ns/op   0 B/op   0 allocs/op

$ GOMAXPROCS=8 go test -bench=BenchmarkParallel -benchmem -benchtime=1000x
BenchmarkParallel-8    1000   12733 ns/op   9 B/op   0 allocs/op
