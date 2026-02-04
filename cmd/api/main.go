package main

import (
	"context"
	"log"
	"main/ozon_fintech/internal/app"
	"main/ozon_fintech/internal/config"
	_ "main/ozon_fintech/internal/docs"
	"main/ozon_fintech/internal/rest"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	cfg := config.Load()
	application := app.BuildApp(cfg)
	mux := http.NewServeMux()
	rest.RegisterRoutes(mux, application.Handler)
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	go func() {
		log.Println("Server started at :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Println("Shutdown error:", err)
	}
}
