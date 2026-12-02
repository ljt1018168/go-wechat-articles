# Go 1.24+
go get -tool go.uber.org/mock/mockgen@v0.6.0
go tool mockgen -destination=mock_notify.go -package=mocks example.com/mockdemo/notify UserGetter,Sender
