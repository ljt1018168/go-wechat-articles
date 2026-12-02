package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"
)

type Job struct {
	ID       int64
	Attempts int
	Payload  string
}

type Worker struct {
	db     *sql.DB
	name   string
	lease  time.Duration // 租约，必须大于任务 p99 耗时
	poll   time.Duration
	handle func(context.Context, Job) error
}

// claim 把「挑一条」和「占住」压成一条语句，靠单行写的串行化拿原子性。
func (w *Worker) claim() (Job, bool, error) {
	now := time.Now()
	var j Job
	err := w.db.QueryRow(`
		UPDATE jobs
		   SET status='running', worker=?, lease_until=?, attempts=attempts+1, updated_at=?
		 WHERE id = (SELECT id FROM jobs WHERE status='pending' ORDER BY id LIMIT 1)
		   AND status='pending'
		RETURNING id, attempts, payload`,
		w.name, now.Add(w.lease).UnixMilli(), now.UnixMilli(),
	).Scan(&j.ID, &j.Attempts, &j.Payload)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil // 队列空了
	}
	if err != nil {
		return Job{}, false, err
	}
	return j, true, nil
}

// Run 领一条跑一条；ctx 一取消就停止领新任务（在跑的还是要跑完）。
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		j, ok, err := w.claim()
		if err != nil {
			slog.Error("claim failed", "worker", w.name, "err", err)
			time.Sleep(w.poll)
			continue
		}
		if !ok {
			select {
			case <-ctx.Done():
				return
			case <-time.After(w.poll):
			}
			continue
		}
		w.exec(ctx, j)
	}
}

func (w *Worker) exec(ctx context.Context, j Job) {
	hbCtx, stop := context.WithCancel(ctx)
	defer stop()
	go w.heartbeat(hbCtx, j.ID) // 长任务靠它续命

	if err := w.handle(ctx, j); err != nil {
		w.release(j)
		return
	}
	w.finish(j)
}

// heartbeat 续租。租约的三分之一续一次，留出两次容错。
func (w *Worker) heartbeat(ctx context.Context, id int64) {
	t := time.NewTicker(w.lease / 3)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.db.Exec(`UPDATE jobs SET lease_until=?
				WHERE id=? AND status='running' AND worker=?`,
				time.Now().Add(w.lease).UnixMilli(), id, w.name)
		}
	}
}

// finish 带 fencing token：任务已被别人领走时，这次结果直接丢弃。
func (w *Worker) finish(j Job) {
	res, err := w.db.Exec(`UPDATE jobs SET status='done', updated_at=?
		WHERE id=? AND status='running' AND worker=?`,
		time.Now().UnixMilli(), j.ID, w.name)
	if err != nil {
		slog.Error("finish failed", "id", j.ID, "err", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		slog.Warn("lease lost before finish", "id", j.ID, "worker", w.name)
	}
}

func (w *Worker) release(j Job) {
	w.db.Exec(`UPDATE jobs SET status='pending', worker='', updated_at=?
		WHERE id=? AND worker=?`, time.Now().UnixMilli(), j.ID, w.name)
}
