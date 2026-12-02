# 用 package 模式，因为它能正确解析跨包参数类型（这里的 store.User）
go install go.uber.org/mock/mockgen@v0.6.0

# go:generate 指令写在 internal/mocks/generate.go 里
#go:generate mockgen -destination=mock_notify.go -package=mocks example.com/mockdemo/notify UserGetter,Sender

go generate ./...
