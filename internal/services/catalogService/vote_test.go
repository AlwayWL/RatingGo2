package catalogService

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/stretchr/testify/require"
)

var failed = errors.New("dependency unavailable")

type storageStub struct {
	movie  models.Movie
	user   models.User
	err    error
	events map[int64]bool
	ids    []int64
}

func (storageMock *storageStub) MovieExists(_ context.Context, id int64) (bool, error) {
	return storageMock.movie.ID == id, nil
}

func TestDirectDeletionInvalidatesCachedMovie(test *testing.T) {
	cache := &cacheStub{movie: models.Movie{ID: 7}}
	service := New(&storageStub{}, &rpcStub{}, cache)
	_, err := service.Movie(test.Context(), 7)
	require.ErrorIs(test, err, models.ErrNotFound)
	require.Zero(test, cache.movie.ID)
}

func (storageMock *storageStub) Movie(_ context.Context, id int64) (models.Movie, error) {
	if storageMock.err != nil {
		return models.Movie{}, storageMock.err
	}
	if storageMock.movie.ID != id {
		return models.Movie{}, models.ErrNotFound
	}
	return storageMock.movie, nil
}

func (storageMock *storageStub) Movies(context.Context) ([]models.Movie, error) {
	return []models.Movie{storageMock.movie}, storageMock.err
}

func (storageMock *storageStub) User(_ context.Context, login string) (models.User, error) {
	if storageMock.err != nil {
		return models.User{}, storageMock.err
	}
	if login != "admin" {
		return models.User{}, models.ErrNotFound
	}
	return storageMock.user, nil
}

func (storageMock *storageStub) AddMovie(_ context.Context, title string, year int, details models.MovieDetails) (models.Movie, error) {
	return models.Movie{ID: 10, Title: title, Year: year}, storageMock.err
}

func (storageMock *storageStub) VoterNames(_ context.Context, ids []int64) ([]string, error) {
	storageMock.ids = ids
	return []string{"Анна"}, storageMock.err
}

func (storageMock *storageStub) ApplyRating(_ context.Context, event models.RatingSubmitted) (bool, error) {
	if storageMock.err != nil || storageMock.events[event.EventID] {
		return false, storageMock.err
	}
	storageMock.events[event.EventID] = true
	storageMock.movie.Count++
	storageMock.movie.Sum += int64(event.Score)
	return true, nil
}

type rpcStub struct {
	err   error
	votes [][3]int64
}

func (ratingsMock *rpcStub) SubmitRating(_ context.Context, user, movie int64, score int32) error {
	ratingsMock.votes = append(ratingsMock.votes, [3]int64{user, movie, int64(score)})
	return ratingsMock.err
}

func (ratingsMock *rpcStub) ListVoters(context.Context, int64) ([]int64, error) {
	return []int64{2}, ratingsMock.err
}

type cacheStub struct {
	movie                     models.Movie
	getErr, setErr, deleteErr error
}

func (cacheMock *cacheStub) Get(context.Context, int64) (models.Movie, error) {
	return cacheMock.movie, cacheMock.getErr
}

func (cacheMock *cacheStub) Set(_ context.Context, movie models.Movie) error {
	if cacheMock.setErr != nil {
		return cacheMock.setErr
	}
	cacheMock.movie = movie
	return nil
}

func (cacheMock *cacheStub) Delete(context.Context, int64) error {
	if cacheMock.deleteErr != nil {
		return cacheMock.deleteErr
	}
	cacheMock.movie = models.Movie{}
	return nil
}

func TestVoteAndVoters(test *testing.T) {
	ctx := test.Context()
	db := &storageStub{movie: models.Movie{ID: 7}}
	rpc := &rpcStub{}
	service := New(db, rpc, &cacheStub{})
	for _, score := range []int32{0, 6} {
		require.ErrorIs(test, service.Vote(ctx, 2, 7, score), models.ErrInvalid)
	}
	require.ErrorIs(test, service.Vote(ctx, 0, 7, 5), models.ErrInvalid)
	require.ErrorIs(test, service.Vote(ctx, 2, 0, 5), models.ErrInvalid)
	require.ErrorIs(test, service.Vote(ctx, 2, 999, 5), models.ErrNotFound)
	require.Empty(test, rpc.votes)
	require.NoError(test, service.Vote(ctx, 2, 7, 1))
	require.NoError(test, service.Vote(ctx, 2, 7, 5))
	require.Equal(test, [][3]int64{{2, 7, 1}, {2, 7, 5}}, rpc.votes)
	rpc.err = models.ErrDuplicate
	require.ErrorIs(test, service.Vote(ctx, 2, 7, 5), models.ErrDuplicate)
	rpc.err = failed
	require.ErrorIs(test, service.Vote(ctx, 2, 7, 5), failed)
	_, err := service.Voters(ctx, 7)
	require.ErrorIs(test, err, failed)
	rpc.err = nil
	names, err := service.Voters(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, []string{"Анна"}, names)
	require.Equal(test, []int64{2}, db.ids)
}

func TestMovieCacheAndRepeatedRating(test *testing.T) {
	ctx := test.Context()
	db := &storageStub{movie: models.Movie{ID: 7, Sum: 4, Count: 1}, events: make(map[int64]bool)}
	cache := &cacheStub{}
	service := New(db, &rpcStub{}, cache)

	movie, err := service.Movie(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, "4,0", movie.Rating())
	require.Equal(test, movie, cache.movie)
	db.err = failed
	movie, err = service.Movie(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, "4,0", movie.Rating())
	event := models.RatingSubmitted{EventID: 11, MovieID: 7, Score: 5}
	require.ErrorIs(test, service.ApplyRating(ctx, event), failed)
	db.err = nil
	cache.deleteErr = failed
	require.NoError(test, service.ApplyRating(ctx, event))
	require.Equal(test, int64(2), db.movie.Count)
	cache.deleteErr = nil
	require.NoError(test, service.ApplyRating(ctx, event))
	require.NoError(test, service.ApplyRating(ctx, event))
	require.Empty(test, cache.movie)
	movie, err = service.Movie(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, "4,5", movie.Rating())
	require.Equal(test, int64(2), movie.Count)

	cache.getErr = failed
	cache.setErr = failed
	movie, err = service.Movie(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, "4,5", movie.Rating())
	_, err = service.Movie(ctx, 999)
	require.ErrorIs(test, err, models.ErrNotFound)
}

func TestLoginAndAddMovie(test *testing.T) {
	ctx := test.Context()
	db := &storageStub{user: models.User{ID: 1, Name: "Администратор", Role: "admin", PasswordHash: unknownPasswordHash}}
	service := New(db, &rpcStub{}, &cacheStub{})
	user, err := service.Login(ctx, " Admin ", "FilmAdmin!2026")
	require.NoError(test, err)
	require.Equal(test, int64(1), user.ID)
	require.Empty(test, user.PasswordHash)
	_, err = service.Login(ctx, "admin", "bad")
	require.ErrorIs(test, err, models.ErrLogin)
	_, err = service.Login(ctx, "missing", "FilmAdmin!2026")
	require.ErrorIs(test, err, models.ErrLogin)
	db.err = failed
	_, err = service.Login(ctx, "admin", "FilmAdmin!2026")
	require.ErrorIs(test, err, failed)
	db.err = nil

	for _, testCase := range []struct {
		title string
		year  int
	}{
		{" ", 2024}, {strings.Repeat("я", 121), 2024}, {"Фильм", 1887}, {"Фильм", 2101},
	} {
		_, err = service.AddMovie(ctx, testCase.title, testCase.year, models.MovieDetails{})
		require.ErrorIs(test, err, models.ErrInvalid)
	}
	movie, err := service.AddMovie(ctx, " Фильм ", 2024, models.MovieDetails{})
	require.NoError(test, err)
	require.Equal(test, "Фильм", movie.Title)
	require.Equal(test, "Пока нет оценок", movie.Rating())
	movies, err := service.Movies(ctx)
	require.NoError(test, err)
	require.Len(test, movies, 1)
}

func (storageMock *storageStub) UpdateDetails(context.Context, int64, models.MovieDetails) error {
	return nil
}

func (storageMock *storageStub) DeleteMovie(context.Context, int64) error { return nil }

func (storageMock *storageStub) Photo(context.Context, int64) ([]byte, error) {
	return nil, models.ErrNotFound
}

func TestMovieChangesInvalidateCard(test *testing.T) {
	ctx := test.Context()
	cache := &cacheStub{movie: models.Movie{ID: 7}}
	service := New(&storageStub{}, &rpcStub{}, cache)
	require.ErrorIs(test, service.UpdateDetails(ctx, 7, models.MovieDetails{Description: strings.Repeat("я", 4001)}), models.ErrInvalid)
	require.NoError(test, service.UpdateDetails(ctx, 7, models.MovieDetails{Description: "Фильм"}))
	require.Zero(test, cache.movie.ID)
	cache.movie.ID = 7
	require.NoError(test, service.DeleteMovie(ctx, 7))
	require.Zero(test, cache.movie.ID)
	_, err := service.Photo(ctx, 7)
	require.ErrorIs(test, err, models.ErrNotFound)
}
