package bootstrap

import (
	"github.com/AlwayWL/RatingGo/internal/services/catalogService"
	"github.com/AlwayWL/RatingGo/internal/services/processors/rating_processor"
)

// InitRatingProcessor связывает разбор сообщения Kafka с пересчётом рейтинга.
func InitRatingProcessor(service *catalogService.CatalogService) *rating_processor.Processor {
	return rating_processor.New(service)
}
