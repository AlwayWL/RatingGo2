package ratingsService

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// SubmitRating повторно проверяет оба ID и балл перед вызовом SaveRating.
func (service *Service) SubmitRating(ctx context.Context, userID, movieID int64, score int32) error {
	if userID <= 0 || movieID <= 0 || !models.ValidScore(score) {
		return models.ErrInvalid
	}
	return service.voteStorage.SaveRating(ctx, userID, movieID, score)
}
