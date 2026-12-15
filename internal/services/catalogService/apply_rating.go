package catalogService

import (
	"context"
	"log/slog"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// ApplyRating передаёт событие из Kafka в PostgreSQL и сбрасывает кэш карточки.
func (service *CatalogService) ApplyRating(ctx context.Context, event models.RatingSubmitted) error {
	service.cacheLock.Lock()
	defer service.cacheLock.Unlock()

	updated, err := service.catalogStorage.ApplyRating(ctx, event)
	if err != nil {
		return err
	}
	// Сбой Redis не должен задерживать следующие события после записи итогов.
	service.invalidateMovie(ctx, event.MovieID)
	slog.InfoContext(ctx, "Kafka RatingSubmitted", "event_id", event.EventID, "movie_id", event.MovieID, "updated", updated)
	return nil
}

// invalidateMovie удаляет старую карточку из Redis и пишет в лог при ошибке.
func (service *CatalogService) invalidateMovie(ctx context.Context, movieID int64) {
	if err := service.movieCache.Delete(ctx, movieID); err != nil {
		slog.WarnContext(ctx, "invalidate cached movie", "error", err)
	}
}
