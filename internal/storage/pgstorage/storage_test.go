package pgstorage_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/AlwayWL/RatingGo/internal/storage/pgstorage"
	"github.com/AlwayWL/RatingGo/internal/storage/ratingspg"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

type row struct {
	data []any
	err  error
}

func (result row) Scan(dest ...any) error {
	if result.err != nil {
		return result.err
	}
	for index, value := range result.data {
		reflect.ValueOf(dest[index]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

type rows struct {
	pgx.Rows
	data     [][]any
	position int
}

func (result *rows) Next() bool { result.position++; return result.position <= len(result.data) }

func (result *rows) Scan(destinations ...any) error {
	return (row{data: result.data[result.position-1]}).Scan(destinations...)
}

func (result *rows) Close() {}

func (result *rows) Err() error { return nil }

type dbStub struct {
	row  row
	rows [][]any
	err  error
	tag  string
	sql  string
	args []any
}

func (database *dbStub) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	database.sql, database.args = query, args
	return pgconn.NewCommandTag(database.tag), database.err
}

func (database *dbStub) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	database.sql, database.args = query, args
	return &rows{data: database.rows}, database.err
}

func (database *dbStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	database.sql, database.args = query, args
	return database.row
}

func TestCatalogQueries(test *testing.T) {
	ctx := test.Context()
	db := &dbStub{}
	catalog := pgstorage.NewPGStorage(db)
	require.NoError(test, catalog.Init(ctx))
	require.Contains(test, db.sql, "CREATE SCHEMA IF NOT EXISTS catalog")
	db.row = row{data: []any{int64(7), "Полночный сеанс", 2025, int64(4), int64(1), "", false}}
	movie, err := catalog.Movie(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, "4,0", movie.Rating())
	require.Equal(test, []any{int64(7)}, db.args)
	db.rows = [][]any{db.row.data}
	movies, err := catalog.Movies(ctx)
	require.NoError(test, err)
	require.Equal(test, []models.Movie{movie}, movies)
	_, err = catalog.AddMovie(ctx, "Полночный сеанс", 2025, models.MovieDetails{})
	require.NoError(test, err)
	require.Contains(test, db.sql, "INSERT INTO catalog.movies")
	db.row = row{data: []any{int64(2), "Анна", "user", "hash"}}
	user, err := catalog.User(ctx, "anna")
	require.NoError(test, err)
	require.Equal(test, models.User{ID: 2, Name: "Анна", Role: "user", PasswordHash: "hash"}, user)
	db.row = row{err: pgx.ErrNoRows}
	_, err = catalog.User(ctx, "missing")
	require.ErrorIs(test, err, models.ErrNotFound)
	db.rows = [][]any{{"Анна"}, {"Борис"}}
	names, err := catalog.VoterNames(ctx, []int64{2, 3})
	require.NoError(test, err)
	require.Equal(test, []string{"Анна", "Борис"}, names)

	db.tag = "UPDATE 1"
	event := models.RatingSubmitted{EventID: 11, MovieID: 7, Score: 5}
	changed, err := catalog.ApplyRating(ctx, event)
	require.NoError(test, err)
	require.True(test, changed)
	require.Contains(test, db.sql, "ON CONFLICT (event_id) DO NOTHING")
	require.Equal(test, []any{int64(11), int64(7), int32(5)}, db.args)
	db.tag = "UPDATE 0"
	changed, err = catalog.ApplyRating(ctx, event)
	require.NoError(test, err)
	require.False(test, changed)
	db.err = errors.New("database offline")
	_, err = catalog.Movies(ctx)
	require.ErrorIs(test, err, db.err)
	_, err = catalog.VoterNames(ctx, nil)
	require.ErrorIs(test, err, db.err)
}

func TestRatingsQueries(test *testing.T) {
	ctx := test.Context()
	db := &dbStub{tag: "INSERT 0 1"}
	ratings := ratingspg.NewPGStorage(db)
	require.NoError(test, ratings.Init(ctx))
	require.Contains(test, db.sql, "UNIQUE (user_id, movie_id)")
	require.NoError(test, ratings.SaveRating(ctx, 2, 7, 5))
	require.Contains(test, db.sql, "INSERT INTO ratings.votes")
	require.Contains(test, db.sql, "INSERT INTO ratings.outbox")
	require.Equal(test, []any{int64(2), int64(7), int32(5)}, db.args)
	db.tag = "INSERT 0 0"
	require.ErrorIs(test, ratings.SaveRating(ctx, 2, 7, 5), models.ErrDuplicate)
	db.err = errors.New("database offline")
	require.ErrorIs(test, ratings.SaveRating(ctx, 3, 7, 1), db.err)
	_, err := ratings.Voters(ctx, 7)
	require.ErrorIs(test, err, db.err)
	db.err = nil
	db.rows = [][]any{{int64(2)}, {int64(3)}}
	ids, err := ratings.Voters(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, []int64{2, 3}, ids)
	db.row = row{err: pgx.ErrNoRows}
	_, err = ratings.NextEvent(ctx)
	require.ErrorIs(test, err, models.ErrNotFound)
	db.row = row{data: []any{int64(17), int64(7), int32(5)}}
	event, err := ratings.NextEvent(ctx)
	require.NoError(test, err)
	require.Equal(test, models.RatingSubmitted{EventID: 17, MovieID: 7, Score: 5}, event)
	require.NoError(test, ratings.MarkSent(ctx, 17))
	require.Contains(test, db.sql, "DELETE FROM ratings.outbox")
}

func TestUpdateDeleteAndPhoto(test *testing.T) {
	ctx := test.Context()
	db := &dbStub{tag: "UPDATE 1"}
	storageMock := pgstorage.NewPGStorage(db)
	database := models.MovieDetails{Description: "Описание"}
	require.NoError(test, storageMock.UpdateDetails(ctx, 7, database))
	require.Contains(test, db.sql, "COALESCE")
	require.NoError(test, storageMock.DeleteMovie(ctx, 7))
	require.Contains(test, db.sql, "DELETE FROM catalog.movies")
	db.tag = "UPDATE 0"
	require.ErrorIs(test, storageMock.UpdateDetails(ctx, 7, database), models.ErrNotFound)
	require.ErrorIs(test, storageMock.DeleteMovie(ctx, 7), models.ErrNotFound)
	db.row = row{data: []any{[]byte("photo")}}
	photo, err := storageMock.Photo(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, []byte("photo"), photo)
	db.row = row{err: pgx.ErrNoRows}
	_, err = storageMock.Photo(ctx, 7)
	require.ErrorIs(test, err, models.ErrNotFound)
}
