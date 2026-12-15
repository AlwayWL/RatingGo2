package ratings_api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/AlwayWL/RatingGo/internal/models"
	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RatingsService описывает операции сервиса оценок для gRPC-сервера.
type RatingsService interface {
	// SubmitRating проверяет и сохраняет голос в ratingsService/submit_rating.go.
	SubmitRating(ctx context.Context, userID, movieID int64, score int32) error
	// ListVoters получает ID пользователей в ratingsService/list_voters.go.
	ListVoters(ctx context.Context, movieID int64) ([]int64, error)
}

type Server struct {
	ratingsProto.UnimplementedRatingsServer
	ratingsService RatingsService
}

// New связывает обработчики gRPC с сервисом оценок.
func New(ratingsService RatingsService) *Server {
	return &Server{ratingsService: ratingsService}
}

// rpcError переводит ошибку сервиса в код gRPC. Повторный голос даёт AlreadyExists.
func rpcError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrDuplicate):
		return status.Error(codes.AlreadyExists, err.Error())
	default:
		slog.ErrorContext(ctx, "ratings storage", "error", err)
		return status.Error(codes.Internal, "ratings storage failed")
	}
}
