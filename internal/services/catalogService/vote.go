package catalogService

import (
	"context"
	"log/slog"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// Vote проверяет ID, балл и наличие фильма, затем передаёт голос клиенту gRPC.
func (service *CatalogService) Vote(ctx context.Context, userID, movieID int64, score int32) error {
	if userID <= 0 || movieID <= 0 || !models.ValidScore(score) {
		return models.ErrInvalid
	}
	// Перед отправкой голоса проверяем, что фильм есть в каталоге.
	_, err := service.catalogStorage.Movie(ctx, movieID)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "gRPC SubmitRating", "movie_id", movieID, "user_id", userID)
	//ждёт ответа второго сервиса. ratings_client/submit_rating.go.
	return service.ratingsClient.SubmitRating(ctx, userID, movieID, score)
}
