// 旧写法（已验证废弃）
// import "go.opentelemetry.io/otel/log/global"
// global.SetLoggerProvider(provider)

// 新写法
import "go.opentelemetry.io/otel"

otel.SetLoggerProvider(provider)
