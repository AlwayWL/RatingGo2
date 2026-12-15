package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/AlwayWL/RatingGo/internal/api/ratings_api"
	"github.com/AlwayWL/RatingGo/internal/producer"
	"github.com/AlwayWL/RatingGo/internal/services/ratingsService"
	"github.com/AlwayWL/RatingGo/internal/storage/ratingspg"
	"github.com/segmentio/kafka-go"
)

// InitRatingsStorage открывает PostgreSQL и готовит таблицы оценок.
func InitRatingsStorage(ctx context.Context, settings config.DatabaseConfig) (*ratingspg.PGStorage, func(), error) {
	db, err := openPGStorage(ctx, settings)
	if err != nil {
		return nil, nil, err
	}
	storage := ratingspg.NewPGStorage(db)
	if err := storage.Init(ctx); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("init ratings tables: %w", err)
	}
	return storage, db.Close, nil
}

// InitRatingsAPI связывает хранилище голосов, сервис оценок и обработчики gRPC.
func InitRatingsAPI(storage *ratingspg.PGStorage) *ratings_api.Server {
	service := ratingsService.New(storage)
	return ratings_api.New(service)
}

// InitRatingPublisher настраивает отправку событий из outbox в топик Kafka.
func InitRatingPublisher(settings config.KafkaConfig, storage *ratingspg.PGStorage) (*producer.Publisher, func()) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(fmt.Sprintf("%s:%d", settings.Host, settings.Port)),
		Topic:        settings.RatingSubmittedTopicName,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchSize:    1,
		MaxAttempts:  1,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	}
	return producer.New(storage, writer), func() { _ = writer.Close() }
}
