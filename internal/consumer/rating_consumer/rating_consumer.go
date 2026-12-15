package rating_consumer

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

// Reader получает сообщения из Kafka и подтверждает позицию чтения.
type Reader interface {
	// FetchMessage читает следующее сообщение Kafka без подтверждения.
	FetchMessage(ctx context.Context) (kafka.Message, error)
	// CommitMessages подтверждает позицию чтения после обработки сообщения.
	CommitMessages(ctx context.Context, messages ...kafka.Message) error
}

// RatingProcessor обрабатывает содержимое сообщения перед подтверждением чтения.
type RatingProcessor interface {
	// Handle проверяет событие и передаёт его каталогу в rating_processor/handle.go.
	Handle(ctx context.Context, data []byte) error
}

type Consumer struct {
	reader     Reader
	processor  RatingProcessor
	retryDelay time.Duration
}

// New подключает читателя Kafka к обработчику и задаёт паузу между попытками.
func New(reader Reader, processor RatingProcessor, retryDelay time.Duration) *Consumer {
	return &Consumer{reader: reader, processor: processor, retryDelay: retryDelay}
}
