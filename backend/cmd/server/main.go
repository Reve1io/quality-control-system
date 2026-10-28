package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/handler"
	repository "github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	repository, err := repository.NewPostgresRepository(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer repository.Close()

	service := service.NewService(repository, cfg)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.NewHandler(service, repository, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("backend quality control system listening on %s", ":8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
