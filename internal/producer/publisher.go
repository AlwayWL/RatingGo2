package producer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/segmentio/kafka-go"
)

// Outbox хранит задания на отправку событий в Kafka.
type Outbox interface {
	// NextEvent читает задание из ratings.outbox в ratingspg/outbox.go.
	NextEvent(ctx context.Context) (models.RatingSubmitted, error)
	// MarkSent удаляет задание после подтверждения Kafka.
	MarkSent(ctx context.Context, eventID int64) error
}

// Writer отправляет сообщения в настроенный топик Kafka.
type Writer interface {
	// WriteMessages передаёт подготовленные сообщения брокеру Kafka.
	WriteMessages(ctx context.Context, messages ...kafka.Message) error
}

type Publisher struct {
	outbox      Outbox
	kafkaWriter Writer
}

// New связывает очередь заданий в PostgreSQL с отправителем Kafka.
func New(outbox Outbox, kafkaWriter Writer) *Publisher {
	return &Publisher{outbox: outbox, kafkaWriter: kafkaWriter}
}

// SendNext отправляет одно событие в Kafka и после подтверждения удаляет задание из outbox.
func (publisher *Publisher) SendNext(ctx context.Context) error {
	event, err := publisher.outbox.NextEvent(ctx)
	if errors.Is(err, models.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	// RatingSubmitted содержит только целые числа.
	data, _ := json.Marshal(event)
	movieKey := strconv.FormatInt(event.MovieID, 10)
	message := kafka.Message{Key: []byte(movieKey),
		Value: data}
	err = publisher.kafkaWriter.WriteMessages(ctx, message)
	if err != nil {
		return err
	}
	// Убираем запись из outbox только после подтверждения Kafka.
	return publisher.outbox.MarkSent(ctx, event.EventID)
}

// Run по таймеру вызывает SendNext, пока работает сервис оценок.
func (publisher *Publisher) Run(ctx context.Context, interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := publisher.SendNext(ctx); err != nil {
				slog.WarnContext(ctx, "publish RatingSubmitted", "error", err)
			}
		}
	}
}
