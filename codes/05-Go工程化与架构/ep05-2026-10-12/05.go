//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	"example.com/di/domain"
)

var infraSet = wire.NewSet(
	domain.LoadConfig,
	domain.NewLogger,
	domain.OpenDB,
	domain.NewCache,
)

var appSet = wire.NewSet(
	domain.NewUserRepo,
	// 接口绑定的核心一行：说清 domain.UserRepo 由 *domain.PGRepo 满足
	wire.Bind(new(domain.UserRepo), new(*domain.PGRepo)),
	domain.NewOrderService,
	domain.NewServer,
	domain.NewBroker,
	// 按字段类型自动填 App 的字段，省掉手写一个 NewApp
	wire.Struct(new(domain.App), "*"),
)

func InitializeApp() (*domain.App, func(), error) {
	wire.Build(infraSet, appSet)
	return nil, nil, nil
}
