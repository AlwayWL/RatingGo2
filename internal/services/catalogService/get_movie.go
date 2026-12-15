package catalogService

import (
	"context"
	"log/slog"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// Movie ищет карточку в Redis. При попадании проверяет наличие фильма в базе,
// при промахе загружает карточку из PostgreSQL и заполняет кэш.
func (service *CatalogService) Movie(ctx context.Context, movieID int64) (models.Movie, error) {
	service.cacheLock.Lock()
	defer service.cacheLock.Unlock()

	cachedMovie, cacheError := service.movieCache.Get(ctx, movieID)
	if cacheError == nil && cachedMovie.ID == movieID {
		// Прямой DELETE в PostgreSQL обходит сброс кэша в админке.
		exists, err := service.catalogStorage.MovieExists(ctx, movieID)
		if err != nil {
			return models.Movie{}, err
		}
		if !exists {
			service.invalidateMovie(ctx, movieID)
			return models.Movie{}, models.ErrNotFound
		}
		slog.InfoContext(ctx, "Redis movie cache hit", "movie_id", movieID)
		return cachedMovie, nil
	}
	// Если ключа нет или Redis недоступен, читаем полную карточку из PostgreSQL.
	movie, err := service.catalogStorage.Movie(ctx, movieID)
	if err != nil {
		return movie, err
	}
	if err := service.movieCache.Set(ctx, movie); err != nil {
		slog.WarnContext(ctx, "Redis movie cache write", "error", err)
	}
	return movie, nil
}
