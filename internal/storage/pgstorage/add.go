package pgstorage

import (
	"context"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// AddMovie вставляет фильм в catalog.movies и возвращает его с присвоенным ID.
func (storage *PGStorage) AddMovie(ctx context.Context, title string, year int, details models.MovieDetails) (models.Movie, error) {
	return scanMovie(storage.db.QueryRow(ctx, `
        INSERT INTO catalog.movies(title, release_year, description, photo) VALUES ($1, $2, $3, $4)
        RETURNING id, title, release_year, 0, 0, description, photo IS NOT NULL`, title, year, details.Description, details.Photo))
}

// UpdateDetails сохраняет описание и заменяет фото, только если передано новое.
func (storage *PGStorage) UpdateDetails(ctx context.Context, movieID int64, details models.MovieDetails) error {
	tag, err := storage.db.Exec(ctx, `UPDATE catalog.movies SET description=$2, photo=COALESCE($3,photo) WHERE id=$1 AND NOT deleted`, movieID, details.Description, details.Photo)
	if err == nil && tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return err
}

// DeleteMovie удаляет фильм из catalog.movies. Связанные оценки удаляет PostgreSQL.
func (storage *PGStorage) DeleteMovie(ctx context.Context, movieID int64) error {
	tag, err := storage.db.Exec(ctx, `DELETE FROM catalog.movies WHERE id=$1`, movieID)
	if err == nil && tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return err
}
