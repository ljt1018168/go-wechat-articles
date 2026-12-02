import (
	"github.com/go-logr/stdr"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

stdr.SetVerbosity(8)
otel.SetLogger(stdr.New(log.New(os.Stdout, "[otel] ", 0)))
