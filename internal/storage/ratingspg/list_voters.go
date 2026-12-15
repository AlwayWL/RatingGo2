package ratingspg

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Voters выбирает ID пользователей, голосовавших за этот фильм, из ratings.votes.
func (storage *PGStorage) Voters(ctx context.Context, movieID int64) ([]int64, error) {
	rows, err := storage.db.Query(ctx, "SELECT user_id FROM ratings.votes WHERE movie_id=$1 ORDER BY user_id", movieID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}
