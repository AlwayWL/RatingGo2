package ratingsService

import (
	"context"
	"errors"
	"testing"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/stretchr/testify/require"
)

type votesStub struct {
	votes map[[2]int64]int32
	err   error
}

func (voteStorage *votesStub) SaveRating(_ context.Context, user, movie int64, score int32) error {
	if voteStorage.err != nil {
		return voteStorage.err
	}
	key := [2]int64{user, movie}
	if _, exists := voteStorage.votes[key]; exists {
		return models.ErrDuplicate
	}
	voteStorage.votes[key] = score
	return nil
}

func (voteStorage *votesStub) Voters(_ context.Context, movie int64) ([]int64, error) {
	var ids []int64
	for key := range voteStorage.votes {
		if key[1] == movie {
			ids = append(ids, key[0])
		}
	}
	return ids, voteStorage.err
}

func TestSubmitRatingAndListVoters(test *testing.T) {
	ctx := test.Context()
	db := &votesStub{votes: make(map[[2]int64]int32)}
	service := New(db)
	for _, values := range [][3]int64{{0, 7, 5}, {2, 0, 5}, {2, 7, 0}, {2, 7, 6}} {
		require.ErrorIs(test, service.SubmitRating(ctx, values[0], values[1], int32(values[2])), models.ErrInvalid)
	}
	require.Empty(test, db.votes)
	require.NoError(test, service.SubmitRating(ctx, 2, 7, 1))
	require.NoError(test, service.SubmitRating(ctx, 2, 8, 5))
	require.ErrorIs(test, service.SubmitRating(ctx, 2, 7, 5), models.ErrDuplicate)
	require.Equal(test, int32(1), db.votes[[2]int64{2, 7}])
	ids, err := service.ListVoters(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, []int64{2}, ids)
	_, err = service.ListVoters(ctx, 0)
	require.ErrorIs(test, err, models.ErrInvalid)
	db.err = errors.New("write failed")
	require.ErrorIs(test, service.SubmitRating(ctx, 3, 7, 5), db.err)
}

func TestListVotersReturnsStorageError(test *testing.T) {
	ctx := test.Context()
	db := NewMockVoteStorage(test)
	errDB := errors.New("database unavailable")
	db.EXPECT().Voters(ctx, int64(7)).Return(nil, errDB).Once()
	ids, err := New(db).ListVoters(ctx, 7)
	require.ErrorIs(test, err, errDB)
	require.Empty(test, ids)
}
