package catalogService

import (
	"context"
	"unicode/utf8"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// UpdateDetails проверяет длину описания, сохраняет изменения и сбрасывает кэш фильма.
func (service *CatalogService) UpdateDetails(ctx context.Context, movieID int64, details models.MovieDetails) error {
	if utf8.RuneCountInString(details.Description) > 4000 {
		return models.ErrInvalid
	}
	service.cacheLock.Lock()
	defer service.cacheLock.Unlock()
	if err := service.catalogStorage.UpdateDetails(ctx, movieID, details); err != nil {
		return err
	}
	service.invalidateMovie(ctx, movieID)
	return nil
}

// DeleteMovie удаляет фильм из базы и затем из кэша.
func (service *CatalogService) DeleteMovie(ctx context.Context, movieID int64) error {
	service.cacheLock.Lock()
	defer service.cacheLock.Unlock()
	if err := service.catalogStorage.DeleteMovie(ctx, movieID); err != nil {
		return err
	}
	service.invalidateMovie(ctx, movieID)
	return nil
}

// Photo запрашивает байты изображения напрямую из PostgreSQL.
func (service *CatalogService) Photo(ctx context.Context, movieID int64) ([]byte, error) {
	return service.catalogStorage.Photo(ctx, movieID)
}
