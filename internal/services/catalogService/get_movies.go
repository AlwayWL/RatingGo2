package catalogService

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// Movies запрашивает весь список фильмов с итогами голосования напрямую из PostgreSQL.
func (service *CatalogService) Movies(ctx context.Context) ([]models.Movie, error) {
	return service.catalogStorage.Movies(ctx)
}
