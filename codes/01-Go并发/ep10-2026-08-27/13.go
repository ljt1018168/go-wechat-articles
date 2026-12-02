// Go 1.23.3
// errgroup 扇出 + semaphore 限流 + context 超时 + 每个阻塞点收 ctx.Done()
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

func callDownstream(ctx context.Context, name string) (string, error) {
	select {
	case <-time.After(30 * time.Millisecond):
		return name + " ok", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func orderFanout(ctx context.Context, limit int) ([]string, error) {
	names := []string{"库存校验", "优惠券核销", "风控检查", "推荐服务"}
	sem := semaphore.NewWeighted(int64(limit))
	g, gctx := errgroup.WithContext(ctx)
	results := make([]string, len(names))

	for i, name := range names {
		if err := sem.Acquire(gctx, 1); err != nil {
			return nil, err // ctx 已取消
		}
		i, name := i, name
		g.Go(func() error {
			defer sem.Release(1)
			r, err := callDownstream(gctx, name)
			if err != nil {
				return err
			}
			results[i] = r
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

func main() {
	// 顶层 ctx 来自一次请求；这里用 WithTimeout 模拟「整单 100ms 超时」
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	results, err := orderFanout(ctx, 4)
	if err != nil {
		fmt.Printf("下单聚合失败：%v（耗时 %v）\n", err, time.Since(start))
		return
	}
	fmt.Printf("下单聚合成功：%v（耗时 %v）\n", results, time.Since(start))
}
