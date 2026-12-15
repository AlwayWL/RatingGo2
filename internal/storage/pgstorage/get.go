package pgstorage

import (
	"context"
	"errors"

	"github.com/AlwayWL/RatingGo/internal/models"

	"github.com/jackc/pgx/v5"
)

// MovieExists проверяет наличие фильма по ID без загрузки всей карточки.
func (storage *PGStorage) MovieExists(ctx context.Context, movieID int64) (bool, error) {
	var exists bool
	err := storage.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM catalog.movies WHERE id=$1 AND NOT deleted)`, movieID).Scan(&exists)
	return exists, err
}

// Movie выбирает один фильм с суммой баллов и числом голосов.
func (storage *PGStorage) Movie(ctx context.Context, movieID int64) (models.Movie, error) {
	query := selectMovies + " AND movie.id=$1"
	row := storage.db.QueryRow(ctx, query, movieID)
	return scanMovie(row)
}

// Movies выбирает все фильмы с итогами голосования в порядке ID.
func (storage *PGStorage) Movies(ctx context.Context) ([]models.Movie, error) {
	rows, err := storage.db.Query(ctx, selectMovies+" ORDER BY movie.id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Movie, error) { return scanMovie(row) })
}

// User читает ID, имя, роль и хеш пароля по логину из catalog.users.
func (storage *PGStorage) User(ctx context.Context, login string) (models.User, error) {
	var user models.User
	err := storage.db.QueryRow(ctx, `
		SELECT id, display_name, role, password_hash FROM catalog.users WHERE login=$1`, login).
		Scan(&user.ID, &user.Name, &user.Role, &user.PasswordHash)
	return user, missing(err)
}

// VoterNames ищет имена в catalog.users по списку ID, полученному по gRPC.
func (storage *PGStorage) VoterNames(ctx context.Context, userIDs []int64) ([]string, error) {
	rows, err := storage.db.Query(ctx, `
        SELECT display_name FROM catalog.users WHERE id = ANY($1::bigint[])
        ORDER BY display_name, id`, userIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// missing заменяет ошибку отсутствия строки в PostgreSQL на ErrNotFound.
func missing(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}
	return err
}

// Photo читает только байты постера. Без фильма или постера возвращает ErrNotFound.
func (storage *PGStorage) Photo(ctx context.Context, movieID int64) ([]byte, error) {
	var data []byte
	err := storage.db.QueryRow(ctx, `SELECT photo FROM catalog.movies WHERE id=$1 AND NOT deleted AND photo IS NOT NULL`, movieID).Scan(&data)
	return data, missing(err)
}
