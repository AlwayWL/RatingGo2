package pgstorage

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// ApplyRating записывает ID события и увеличивает сумму и число голосов только для нового события.
func (storage *PGStorage) ApplyRating(ctx context.Context, event models.RatingSubmitted) (bool, error) {
	// В accepted попадают только новые события по существующим фильмам.
	// При повторе accepted пуст, поэтому счётчик останется прежним.
	const updateTotalsOnce = `
		WITH accepted AS (
			INSERT INTO catalog.rating_events(event_id, movie_id)
			SELECT $1, id FROM catalog.movies WHERE id=$2 AND NOT deleted FOR KEY SHARE
			ON CONFLICT (event_id) DO NOTHING RETURNING movie_id
		)
		INSERT INTO catalog.rating_totals AS totals (movie_id, score_sum, vote_count)
		SELECT movie_id, $3, 1 FROM accepted
		ON CONFLICT (movie_id) DO UPDATE
		SET score_sum = totals.score_sum + EXCLUDED.score_sum,
		    vote_count = totals.vote_count + 1`
	result, err := storage.db.Exec(ctx, updateTotalsOnce, event.EventID, event.MovieID, event.Score)
	return result.RowsAffected() == 1, err
}
