package ratingspg

import (
	"context"
	_ "embed"

	"github.com/AlwayWL/RatingGo/internal/storage/pgstorage"
)

type PGStorage struct {
	db pgstorage.DB
}

// NewPGStorage создаёт хранилище голосов на переданном подключении к БД.
func NewPGStorage(db pgstorage.DB) *PGStorage {
	return &PGStorage{db: db}
}

//go:embed schema.sql
var schema string

// Init готовит таблицы каталога, а затем таблицы голосов и заданий на отправку.
func (storage *PGStorage) Init(ctx context.Context) error {
	// Внешний ключ голосов требует таблицу фильмов даже при первом запуске Оценок.
	if err := pgstorage.NewPGStorage(storage.db).Init(ctx); err != nil {
		return err
	}
	_, err := storage.db.Exec(ctx, schema)
	return err
}
