// 一条慢查询占住连接，看正常查询被拖成什么样（池 20 / 上游 2400 QPS / 慢查询 7 条并发）
package main

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const dsn = "root:@tcp(127.0.0.1:13306)/lab?interpolateParams=true"

func main() {
	const (
		pool     = 20   // 连接池上限
		arrival  = 2400 // 上游固定 2400 QPS
		slowN    = 7    // 同时在跑的慢查询条数
		slowCost = 2.0  // 慢查询占住连接 2 秒
		dur      = 6 * time.Second
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(pool)
	db.SetMaxIdleConns(pool)
	defer db.Close()

	// 慢查询：background ctx，没有超时，占住连接直到跑完
	runCtx, stop := context.WithCancel(context.Background())
	var slowWG sync.WaitGroup
	for i := 0; i < slowN; i++ {
		slowWG.Add(1)
		go func() {
			defer slowWG.Done()
			for runCtx.Err() == nil {
				var x float64
				db.QueryRowContext(context.Background(), "SELECT SLEEP(?)", slowCost).Scan(&x)
			}
		}()
	}

	// 正常查询：开环投放，不管延迟多高，该到多少请求就到多少
	var mu sync.Mutex
	var lats []time.Duration
	var wg sync.WaitGroup
	tick := time.NewTicker(time.Second / arrival)
	deadline := time.Now().Add(dur)
	for now := range tick.C {
		if now.After(deadline) {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			start := time.Now()
			var x float64
			// 一条占连接 5ms 的普通查询（SLEEP 当替身，不吃 CPU，瓶颈只在池上）
			db.QueryRowContext(ctx, "SELECT SLEEP(?)", 0.005).Scan(&x)
			elapsed := time.Since(start)
			mu.Lock()
			lats = append(lats, elapsed)
			mu.Unlock()
		}()
	}
	tick.Stop()
	wg.Wait()
	stop()
	slowWG.Wait()

	ms := make([]float64, len(lats))
	for i, d := range lats {
		ms[i] = float64(d.Microseconds()) / 1000
	}
	sort.Float64s(ms)
	p := func(q float64) float64 { return ms[int(float64(len(ms))*q)] }
	st := db.Stats()
	fmt.Printf("请求 %d，P50 %.1fms，P99 %.1fms，池排队 %d 次，平均排队 %.2fms\n",
		len(ms), p(0.50), p(0.99), st.WaitCount,
		float64(st.WaitDuration.Microseconds())/1000/float64(st.WaitCount+1))
}
