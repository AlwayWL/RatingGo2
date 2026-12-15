package ratingsService

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// ListVoters проверяет ID фильма и запрашивает ID проголосовавших в хранилище оценок.
func (service *Service) ListVoters(ctx context.Context, movieID int64) ([]int64, error) {
	if movieID <= 0 {
		return nil, models.ErrInvalid
	}
	return service.voteStorage.Voters(ctx, movieID)
}
