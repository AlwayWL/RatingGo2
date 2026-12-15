package ratingsService

import (
	"context"
)

// VoteStorage описывает работу сервиса оценок с PostgreSQL.
type VoteStorage interface {
	// SaveRating записывает голос и задание для Kafka в ratingspg/save_rating.go.
	SaveRating(ctx context.Context, userID, movieID int64, score int32) error
	// Voters получает ID проголосовавших в ratingspg/list_voters.go.
	Voters(ctx context.Context, movieID int64) ([]int64, error)
}

type Service struct {
	voteStorage VoteStorage
}

// New подключает хранилище голосов к сервису оценок.
func New(voteStorage VoteStorage) *Service {
	return &Service{voteStorage: voteStorage}
}
