package rating_processor

import (
	"context"
	"errors"
	"testing"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/stretchr/testify/require"
)

type applyFunc func(context.Context, models.RatingSubmitted) error

func (apply applyFunc) ApplyRating(ctx context.Context, event models.RatingSubmitted) error {
	return apply(ctx, event)
}

func TestHandle(test *testing.T) {
	calls := 0
	retry := errors.New("storage failed")
	processor := New(applyFunc(func(_ context.Context, event models.RatingSubmitted) error {
		calls++
		require.Equal(test, models.RatingSubmitted{EventID: 1, MovieID: 7, Score: 5}, event)
		return retry
	}))
	for _, invalid := range []string{"{", "{}", "{\"event_id\":1}", "{\"event_id\":1,\"movie_id\":7,\"score\":6}"} {
		require.NoError(test, processor.Handle(test.Context(), []byte(invalid)))
	}
	require.Zero(test, calls)
	require.ErrorIs(test, processor.Handle(test.Context(), []byte(`{"event_id":1,"movie_id":7,"score":5}`)), retry)
	require.Equal(test, 1, calls)
}
