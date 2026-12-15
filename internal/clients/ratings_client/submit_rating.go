package ratings_client

import (
	"context"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SubmitRating собирает gRPC-запрос из трёх полей и до трёх секунд ждёт ответа.
func (client *Client) SubmitRating(ctx context.Context, userID, movieID int64, score int32) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request := &ratingsProto.SubmitRatingRequest{
		UserId:  userID,
		MovieId: movieID,
		Score:   score,
	}
	// По gRPC запрос попадёт в api/ratings_api/submit_rating.go.
	_, err := client.grpcClient.SubmitRating(ctx, request)

	switch status.Code(err) {
	case codes.AlreadyExists:
		return models.ErrDuplicate
	case codes.InvalidArgument:
		return models.ErrInvalid
	default:
		return err
	}
}
