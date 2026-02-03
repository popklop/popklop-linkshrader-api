package main

import (
	"log"
	"main/ozon_fintech/internal/app"
	"main/ozon_fintech/internal/config"
	_ "main/ozon_fintech/internal/docs"
	"main/ozon_fintech/internal/rest"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	cfg := config.Load()
	application := app.BuildApp(cfg)
	mux := http.NewServeMux()
	rest.RegisterRoutes(mux, application.Handler)
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
