package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/handler"
	"github.com/Reve1io/quality-control-system/internal/publisher"
	repository "github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
	"github.com/Reve1io/quality-control-system/internal/storage"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	repository, err := repository.NewPostgresRepository(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer repository.Close()

	minio, err := storage.NewMinioClient(cfg)
	if err != nil {
		log.Fatal(err)
	}

	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	minioExist, errMinioExist := minio.BucketExists(checkCtx, cfg.MinioBucket)
	if errMinioExist != nil {
		log.Fatal(errMinioExist)
	} else if !minioExist {
		log.Printf("bucket %s not found\n", cfg.MinioBucket)
	} else {
		log.Printf("we already own %s\n", cfg.MinioBucket)
	}

	nc, js, err := publisher.CreateStream(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	storage := storage.StorageMinio{Client: minio}
	service := service.NewService(repository, cfg, &storage, &storage)

	pub := publisher.Publisher{
		Outbox:    repository,
		JetStream: js,
	}

	go func() {
		if err := pub.Run(ctx, 2*time.Second, 10); err != nil {
			log.Printf("publisher stopped with error = %v", err)
		}
	}()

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
