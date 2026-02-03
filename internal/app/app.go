package app

import (
	"main/ozon_fintech/internal/config"
	"main/ozon_fintech/internal/infrastructure/generator"
	"main/ozon_fintech/internal/infrastructure/storage/memory"
	"main/ozon_fintech/internal/infrastructure/storage/postgres"
	"main/ozon_fintech/internal/interfaces"
	rest "main/ozon_fintech/internal/rest"
	service "main/ozon_fintech/internal/service"
)

type App struct {
	Handler *rest.Handler
}

func BuildApp(cfg *config.Config) *App {
	var repo interfaces.LinkRepository

	if cfg.Sotrage == "postgres" {
		db := postgres.PSQLConnect(cfg.DbURL)
		repo = postgres.NewRepository(db)
	} else {
		repo = memory.NewRepos()
	}
	gen := generator.NewGenerator("https://career.ozon.ru/fintech/")
	create := service.NewSortLinkservice(repo, gen, 10)
	resolve := service.NewResolveShortUrlservice(repo)
	handler := rest.NewHandler(create, resolve)
	return &App{Handler: handler}
}
