go test -run=^$ -bench=BenchmarkConcat -benchmem \
  -memprofile=mem_exact.prof -memprofilerate=1 -benchtime=200000x
