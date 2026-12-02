# 所有 goroutine 堆栈
curl -s 'http://127.0.0.1:6060/debug/pprof/goroutine?debug=2' > g.txt
# 统计卡在同一处的数量
grep -A2 '^goroutine ' g.txt | grep -E 'chan receive|select|sync\.' | sort | uniq -c | sort -nr | head
