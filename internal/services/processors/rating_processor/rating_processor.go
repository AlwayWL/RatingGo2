package rating_processor

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// Catalog принимает проверенные события из Kafka для пересчёта рейтинга.
type Catalog interface {
	// ApplyRating обновляет итоги в catalogService/apply_rating.go.
	ApplyRating(ctx context.Context, event models.RatingSubmitted) error
}

type Processor struct {
	catalogService Catalog
}

// New подключает сервис каталога к обработчику сообщений.
func New(catalogService Catalog) *Processor {
	return &Processor{catalogService: catalogService}
}
