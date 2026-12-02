# generated 模式写 strict（v2 默认）
golangci-lint run --enable-only errcheck ./internal/genc/
#  -> internal/genc/gen_c.go:15:16: Error return value of `json.Unmarshal` is not checked (errcheck)

# generated 模式写 lax（v1 默认）
#  -> 0 issues.
