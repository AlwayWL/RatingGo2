package ratingspg

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// SaveRating одной SQL-командой сохраняет голос и задание для Kafka.
// При повторном голосе за тот же фильм возвращает ErrDuplicate.
func (storage *PGStorage) SaveRating(ctx context.Context, userID, movieID int64, score int32) error {
	// ID нового голоса становится event_id в outbox, по нему каталог распознаёт повторы.
	const saveVoteAndEvent = `
		WITH vote AS (
			INSERT INTO ratings.votes(user_id, movie_id, score) VALUES ($1,$2,$3)
			ON CONFLICT (user_id, movie_id) DO NOTHING RETURNING id, movie_id, score
		)
		INSERT INTO ratings.outbox(event_id, movie_id, score)
		SELECT id, movie_id, score FROM vote`
	result, err := storage.db.Exec(ctx, saveVoteAndEvent, userID, movieID, score)
	if err != nil {
		return err
	}
	// Повторный голос не создаёт строку в outbox.
	if result.RowsAffected() == 0 {
		return models.ErrDuplicate
	}
	return nil
}
