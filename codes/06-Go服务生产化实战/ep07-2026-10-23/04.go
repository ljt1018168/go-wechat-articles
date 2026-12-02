package canary

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

// versionGate 给灰度版本加并发上限：抢不到槽位就回落旧版本，
// 而不是让请求在灰度版本门口排队。
type versionGate struct {
	slots    chan struct{}
	maxWait  time.Duration
	hits     atomic.Int64
	fellBack atomic.Int64
}

func newVersionGate(slots int, maxWait time.Duration) *versionGate {
	return &versionGate{slots: make(chan struct{}, slots), maxWait: maxWait}
}

func (g *versionGate) tryAcquire(ctx context.Context) bool {
	select {
	case g.slots <- struct{}{}:
		return true
	default:
	}
	timer := time.NewTimer(g.maxWait)
	defer timer.Stop()
	select {
	case g.slots <- struct{}{}:
		return true
	case <-timer.C:
		return false
	case <-ctx.Done():
		return false
	}
}

func (g *versionGate) release() { <-g.slots }

// withFallback 把灰度版本包一层：进得去就走新版本，进不去立刻走旧版本。
func withFallback(g *versionGate, canary, stable http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !g.tryAcquire(r.Context()) {
			g.fellBack.Add(1)
			w.Header().Set("X-Version", "stable-fallback")
			stable.ServeHTTP(w, r)
			return
		}
		defer g.release()
		g.hits.Add(1)
		w.Header().Set("X-Version", "canary")
		canary.ServeHTTP(w, r)
	})
}
