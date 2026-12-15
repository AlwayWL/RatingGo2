package bootstrap

import (
	"fmt"
	"time"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/AlwayWL/RatingGo/internal/consumer/rating_consumer"
	"github.com/AlwayWL/RatingGo/internal/services/processors/rating_processor"
	"github.com/segmentio/kafka-go"
)

// InitRatingConsumer создаёт читателя Kafka для группы каталога и подключает обработчик оценок.
func InitRatingConsumer(settings config.KafkaConfig, processor *rating_processor.Processor) (*rating_consumer.Consumer, func()) {
	brokers := []string{fmt.Sprintf("%s:%d", settings.Host, settings.Port)}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       settings.RatingSubmittedTopicName,
		GroupID:     "catalog-rating-v1",
		StartOffset: kafka.FirstOffset,
		MaxWait:     500 * time.Millisecond,
	})
	return rating_consumer.New(reader, processor, 300*time.Millisecond), func() { _ = reader.Close() }
}
