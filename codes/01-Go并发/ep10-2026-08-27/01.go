// Go 1.23.3
// 用 errgroup.WithContext 做「扇出-聚合」(scatter-gather)
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

// callService 模拟一次下游调用，fail=true 时返回错误
func callService(ctx context.Context, name string, d time.Duration, fail bool) error {
	select {
	case <-time.After(d):
		if fail {
			return fmt.Errorf("%s 返回错误", name)
		}
		fmt.Printf("[ok]     %s 完成\n", name)
		return nil
	case <-ctx.Done():
		fmt.Printf("[cancel] %s 收到取消信号，提前退出\n", name)
		return ctx.Err()
	}
}

func main() {
	services := []struct {
		name string
		d    time.Duration
	}{
		{"库存校验", 50 * time.Millisecond},
		{"优惠券核销", 50 * time.Millisecond},
		{"风控检查", 50 * time.Millisecond},
		{"推荐服务", 50 * time.Millisecond},
	}

	start := time.Now()
	g, ctx := errgroup.WithContext(context.Background())
	for _, s := range services {
		s := s
		g.Go(func() error {
			return callService(ctx, s.name, s.d, false)
		})
	}
	err := g.Wait()
	fmt.Printf("总耗时 %v，结果=%v\n", time.Since(start), err)
}
