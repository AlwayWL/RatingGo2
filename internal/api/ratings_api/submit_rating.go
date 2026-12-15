package ratings_api

import (
	"context"

	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
)

// SubmitRating принимает голос по gRPC и передаёт поля запроса сервису оценок.
func (server *Server) SubmitRating(ctx context.Context, request *ratingsProto.SubmitRatingRequest) (*ratingsProto.SubmitRatingResponse, error) {
	userID := request.GetUserId()
	movieID := request.GetMovieId()
	score := request.GetScore()

	err := server.ratingsService.SubmitRating(ctx, userID, movieID, score)
	if err != nil {
		return nil, rpcError(ctx, err)
	}
	return &ratingsProto.SubmitRatingResponse{}, nil
}
