package main

import (
	"context"
	"log"
	"os"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/AlwayWL/RatingGo/internal/bootstrap"
)

// main выбирает файл настроек и запускает каталог.
func main() {
	configPath := os.Getenv("configPath")
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	if err := run(context.Background(), configPath); err != nil {
		log.Fatal(err)
	}
}

// run подключает хранилища и клиент оценок, затем запускает HTTP и чтение Kafka.
func run(ctx context.Context, configPath string) error {
	settings, err := config.LoadConfig(configPath)
	if err != nil {
		return err
	}

	catalogStorage, closeStorage, err := bootstrap.InitPGStorage(ctx, settings.Database)
	if err != nil {
		return err
	}
	defer closeStorage()

	catalogService, closeService, err := bootstrap.InitCatalogService(settings, catalogStorage)
	if err != nil {
		return err
	}
	defer closeService()

	ratingProcessor := bootstrap.InitRatingProcessor(catalogService)
	ratingConsumer, closeConsumer := bootstrap.InitRatingConsumer(settings.Kafka, ratingProcessor)
	defer closeConsumer()
	catalogAPI := bootstrap.InitCatalogAPI(catalogService)

	return bootstrap.AppRun(ctx, catalogAPI, ratingConsumer)
}
