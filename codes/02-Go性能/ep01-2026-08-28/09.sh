# 优化前（+=）
go test -bench=Concat -benchmem -count=10 > old.txt
# 优化后（Builder）
go test -bench=Concat -benchmem -count=10 > new.txt
# 统计显著性对比
benchstat old.txt new.txt
