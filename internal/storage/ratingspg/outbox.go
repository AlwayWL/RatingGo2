package ratingspg

import (
	"context"
	"errors"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/jackc/pgx/v5"
)

// NextEvent берёт из ratings.outbox задание с наименьшим ID события.
func (storage *PGStorage) NextEvent(ctx context.Context) (models.RatingSubmitted, error) {
	var event models.RatingSubmitted
	err := storage.db.QueryRow(ctx, "SELECT event_id, movie_id, score FROM ratings.outbox ORDER BY event_id LIMIT 1").
		Scan(&event.EventID, &event.MovieID, &event.Score)
	if errors.Is(err, pgx.ErrNoRows) {
		return event, models.ErrNotFound
	}
	return event, err
}

// MarkSent удаляет отправленное задание из outbox. Сам голос остаётся в ratings.votes.
func (storage *PGStorage) MarkSent(ctx context.Context, eventID int64) error {
	_, err := storage.db.Exec(ctx, "DELETE FROM ratings.outbox WHERE event_id=$1", eventID)
	return err
}
