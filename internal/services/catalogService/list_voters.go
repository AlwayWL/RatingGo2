package catalogService

import (
	"context"
	"log/slog"
)

// Voters получает ID пользователей по gRPC и находит их имена в базе каталога.
func (service *CatalogService) Voters(ctx context.Context, movieID int64) ([]string, error) {
	slog.InfoContext(ctx, "gRPC ListVoters", "movie_id", movieID)
	// Оценки возвращают ID. Имена хранятся в таблице пользователей каталога.
	userIDs, err := service.ratingsClient.ListVoters(ctx, movieID)
	if err != nil {
		return nil, err
	}
	return service.catalogStorage.VoterNames(ctx, userIDs)
}
