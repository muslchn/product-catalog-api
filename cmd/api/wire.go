//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"net/http"

	"github.com/google/wire"

	"github.com/muslchn/product-catalog-api/internal/app"
	"github.com/muslchn/product-catalog-api/internal/cache"
	"github.com/muslchn/product-catalog-api/internal/config"
	httpHandler "github.com/muslchn/product-catalog-api/internal/handler/http"
	"github.com/muslchn/product-catalog-api/internal/repository"
	"github.com/muslchn/product-catalog-api/internal/usecase"
)

func InitializeServer(ctx context.Context, cfg config.Config) (*http.Server, func(), error) {
	wire.Build(
		app.NewLogger,
		app.NewPostgres,
		app.NewRedis,
		cache.NewRedisCache,
		wire.Bind(new(usecase.ProductCache), new(*cache.RedisCache)),
		repository.NewProductRepository,
		usecase.NewProductUsecase,
		httpHandler.NewProductHandler,
		app.NewRouter,
		app.NewHTTPServer,
		app.NewCacheTTL,
	)
	return nil, nil, nil
}
