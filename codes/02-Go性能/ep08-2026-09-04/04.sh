$ GOMAXPROCS=1 GODEBUG=schedtrace=1000 go run exp1.go 2>&1 | grep SCHED | tail -3
SCHED 0ms:    gomaxprocs=1 idleprocs=0 threads=3 spinningthreads=0 needspinning=1 idlethreads=1 runqueue=0 [0]
SCHED 1004ms: gomaxprocs=1 idleprocs=1 threads=102 spinningthreads=0 needspinning=0 idlethreads=0 runqueue=0 [0]
