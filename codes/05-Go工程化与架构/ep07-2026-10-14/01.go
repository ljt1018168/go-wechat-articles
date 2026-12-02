// internal/lab/lab.go（节选）
package lab

import (
	"context"
	"sync"
	"time"

	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

// Resource 构造一个带 service.name 的 Resource。
func Resource(service string) *sdkresource.Resource {
	return sdkresource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(service),
		semconv.ServiceVersion("1.0.0"),
	)
}

// MemExporter 是一个只计数的 SpanExporter。
// delay 用来模拟慢后端，观察 BatchSpanProcessor 的背压行为。
type MemExporter struct {
	delay time.Duration
	mu    sync.Mutex
	spans int
	calls int
}

func NewMemExporter(delay time.Duration) *MemExporter {
	return &MemExporter{delay: delay}
}

func (e *MemExporter) ExportSpans(ctx context.Context, s []sdktrace.ReadOnlySpan) error {
	if e.delay > 0 {
		t := time.NewTimer(e.delay)
		defer t.Stop()
		select {
		case <-t.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	e.mu.Lock()
	e.spans += len(s)
	e.calls++
	e.mu.Unlock()
	return nil
}

func (e *MemExporter) Shutdown(context.Context) error { return nil }
