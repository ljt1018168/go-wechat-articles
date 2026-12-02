package memwatch

import (
	"context"
	"log/slog"
	"os"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"strconv"
	"strings"
	"time"
)

type Watcher struct {
	LimitBytes uint64        // 例如容器 limit 的 90%
	Interval   time.Duration // 建议 15s
	DumpDir    string        // 超阈值时 dump heap profile 的目录
}

var watchClasses = []string{
	"/memory/classes/heap/objects:bytes",
	"/memory/classes/heap/stacks:bytes",
	"/memory/classes/heap/free:bytes",
	"/memory/classes/heap/released:bytes",
	"/memory/classes/metadata/mspan/inuse:bytes",
	"/memory/classes/total:bytes",
}

// RSSBytes 读 /proc/self/statm 第二列（驻留页数）乘页大小。
// 非 Linux 平台请自行替换实现，或直接上报容器侧的 container_memory_working_set_bytes。
func RSSBytes() uint64 {
	b, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) < 2 {
		return 0
	}
	pages, err := strconv.ParseUint(f[1], 10, 64)
	if err != nil {
		return 0
	}
	return pages * uint64(os.Getpagesize())
}

func (w *Watcher) Run(ctx context.Context) {
	t := time.NewTicker(w.Interval)
	defer t.Stop()
	samples := make([]metrics.Sample, len(watchClasses))
	for i, n := range watchClasses {
		samples[i].Name = n
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			metrics.Read(samples)
			v := make(map[string]uint64, len(samples))
			for _, s := range samples {
				v[s.Name] = s.Value.Uint64()
			}
			rss := RSSBytes()
			goGo := v["/memory/classes/total:bytes"] - v["/memory/classes/heap/released:bytes"]

			// 关键：三个数一起打，差额才有意义
			slog.Info("mem",
				"rss_mb", rss>>20,
				"go_mb", goGo>>20,
				"offheap_mb", (rss-goGo)>>20, // 与 Go 无关的部分
				"objects_mb", v["/memory/classes/heap/objects:bytes"]>>20,
				"stacks_mb", v["/memory/classes/heap/stacks:bytes"]>>20,
				"free_mb", v["/memory/classes/heap/free:bytes"]>>20,
				"mspan_mb", v["/memory/classes/metadata/mspan/inuse:bytes"]>>20,
			)

			// 超阈值时自动 dump 一次，别等人来抓
			if w.LimitBytes > 0 && rss > w.LimitBytes {
				f, err := os.CreateTemp(w.DumpDir, "heap-*.pprof")
				if err == nil {
					runtime.GC()
					_ = pprof.WriteHeapProfile(f)
					f.Close()
					slog.Warn("memory over threshold, heap profile dumped", "file", f.Name())
				}
			}
		}
	}
}
