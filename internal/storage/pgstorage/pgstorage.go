package pgstorage

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB описывает выполнение SQL и чтение одной или нескольких строк.
type DB interface {
	// Exec выполняет команду и сообщает, сколько строк она затронула.
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
	// Query возвращает набор строк для перебора.
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
	// QueryRow позволяет прочитать одну строку через Scan.
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
}

type PGStorage struct {
	db DB
}

// NewPGStorage создаёт хранилище каталога на переданном подключении к БД.
func NewPGStorage(db DB) *PGStorage {
	return &PGStorage{db: db}
}

//go:embed schema.sql
var schema string

// Init выполняет schema.sql и готовит таблицы каталога.
func (storage *PGStorage) Init(ctx context.Context) error {
	_, err := storage.db.Exec(ctx, schema)
	return err
}
