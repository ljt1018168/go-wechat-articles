go test -run=^$ -bench=BenchmarkConcat -benchmem \
  -memprofile=mem_concat.prof -count=1
