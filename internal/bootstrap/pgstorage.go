package bootstrap

import (
	"context"
	"fmt"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/AlwayWL/RatingGo/internal/storage/pgstorage"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InitPGStorage открывает PostgreSQL и готовит таблицы каталога.
func InitPGStorage(ctx context.Context, settings config.DatabaseConfig) (*pgstorage.PGStorage, func(), error) {
	db, err := openPGStorage(ctx, settings)
	if err != nil {
		return nil, nil, err
	}
	storage := pgstorage.NewPGStorage(db)
	if err := storage.Init(ctx); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("init catalog tables: %w", err)
	}
	return storage, db.Close, nil
}

// openPGStorage создаёт пул подключений к PostgreSQL по настройкам сервиса.
func openPGStorage(ctx context.Context, settings config.DatabaseConfig) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, settings.URL())
}
