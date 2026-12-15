package rating_consumer

import (
	"context"
	"log/slog"
	"time"
)

// Consume читает по одному сообщению. Сначала обновляем каталог, затем подтверждаем чтение.
func (consumer *Consumer) Consume(ctx context.Context) {
	for ctx.Err() == nil {
		message, err := consumer.reader.FetchMessage(ctx)
		if err != nil {
			consumer.waitForRetry(ctx, "чтение Kafka", err)
			continue
		}

		// При сбое базы повторяем обработку этого же сообщения.
		for ctx.Err() == nil {
			err = consumer.processor.Handle(ctx, message.Value)
			if err == nil {
				break
			}
			consumer.waitForRetry(ctx, "обработка оценки", err)
		}

		// При сбое подтверждения повторяем только подтверждение.
		for ctx.Err() == nil {
			err = consumer.reader.CommitMessages(ctx, message)
			if err == nil {
				break
			}
			consumer.waitForRetry(ctx, "подтверждение Kafka", err)
		}
	}
}

// waitForRetry делает паузу перед повтором или заканчивает ожидание при остановке.
func (consumer *Consumer) waitForRetry(ctx context.Context, operation string, err error) {
	if ctx.Err() != nil {
		return
	}
	slog.WarnContext(ctx, operation, "error", err)
	select {
	case <-ctx.Done():
	case <-time.After(consumer.retryDelay):
	}
}
