$ GOMAXPROCS=4 GODEBUG=schedtrace=1000 go run exp2.go 2>&1 | grep SCHED | tail -1
SCHED 1001ms: gomaxprocs=4 idleprocs=0 threads=5 spinningthreads=0 needspinning=1 idlethreads=0 runqueue=35 [3 47 7 4]
