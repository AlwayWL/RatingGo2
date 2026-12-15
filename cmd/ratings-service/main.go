package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/AlwayWL/RatingGo/internal/bootstrap"
)

// main запускает сервис оценок и обрабатывает сигнал остановки.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	configPath := os.Getenv("configPath")
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	if err := run(ctx, configPath); err != nil {
		log.Fatal(err)
	}
}

// run подключает PostgreSQL, запускает gRPC и отправку событий в Kafka.
func run(ctx context.Context, configPath string) error {
	settings, err := config.LoadConfig(configPath)
	if err != nil {
		return err
	}

	voteStorage, closeStorage, err := bootstrap.InitRatingsStorage(ctx, settings.Database)
	if err != nil {
		return err
	}
	defer closeStorage()

	ratingPublisher, closePublisher := bootstrap.InitRatingPublisher(settings.Kafka, voteStorage)
	defer closePublisher()
	ratingsAPI := bootstrap.InitRatingsAPI(voteStorage)
	return bootstrap.RatingsAppRun(ctx, settings.RatingsAddr, ratingsAPI, ratingPublisher)
}
