package catalogService

import (
	"context"
	"sync"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// CatalogStorage описывает запросы каталога к PostgreSQL в пакете pgstorage.
type CatalogStorage interface {
	// User ищет учётную запись по логину в pgstorage/get.go.
	User(ctx context.Context, login string) (models.User, error)
	// MovieExists проверяет, остался ли фильм в базе после попадания в кэш.
	MovieExists(ctx context.Context, movieID int64) (bool, error)
	// Movies читает список фильмов с итогами голосования в pgstorage/get.go.
	Movies(ctx context.Context) ([]models.Movie, error)
	// Movie читает одну карточку напрямую из PostgreSQL в pgstorage/get.go.
	Movie(ctx context.Context, movieID int64) (models.Movie, error)
	// AddMovie добавляет фильм в pgstorage/add.go.
	AddMovie(ctx context.Context, title string, year int, details models.MovieDetails) (models.Movie, error)
	// UpdateDetails меняет описание и фото в pgstorage/add.go.
	UpdateDetails(ctx context.Context, movieID int64, details models.MovieDetails) error
	// DeleteMovie удаляет строку фильма в pgstorage/add.go.
	DeleteMovie(ctx context.Context, movieID int64) error
	// Photo получает байты постера в pgstorage/get.go.
	Photo(ctx context.Context, movieID int64) ([]byte, error)
	// VoterNames сопоставляет ID пользователей с именами в pgstorage/get.go.
	VoterNames(ctx context.Context, userIDs []int64) ([]string, error)
	// ApplyRating учитывает новое событие один раз в pgstorage/apply_rating.go.
	ApplyRating(ctx context.Context, event models.RatingSubmitted) (bool, error)
}

// RatingsClient связывает каталог с сервисом оценок по gRPC.
type RatingsClient interface {
	// SubmitRating отправляет голос через ratings_client/submit_rating.go.
	SubmitRating(ctx context.Context, userID, movieID int64, score int32) error
	// ListVoters запрашивает ID проголосовавших через ratings_client/list_voters.go.
	ListVoters(ctx context.Context, movieID int64) ([]int64, error)
}

// MovieCache хранит карточки фильмов в Redis. redisstorage/redisstorage.go.
type MovieCache interface {
	// Get читает карточку по ID фильма.
	Get(ctx context.Context, movieID int64) (models.Movie, error)
	// Set кладёт карточку в кэш на пять минут.
	Set(ctx context.Context, movie models.Movie) error
	// Delete удаляет устаревшую карточку.
	Delete(ctx context.Context, movieID int64) error
}

type CatalogService struct {
	catalogStorage CatalogStorage
	ratingsClient  RatingsClient
	movieCache     MovieCache

	// Каталог запущен одним экземпляром. Блокировка согласует заполнение и сброс кэша.
	cacheLock sync.Mutex
}

// New передаёт каталогу хранилище, клиент оценок и кэш карточек.
func New(catalogStorage CatalogStorage, ratingsClient RatingsClient, movieCache MovieCache) *CatalogService {
	return &CatalogService{
		catalogStorage: catalogStorage,
		ratingsClient:  ratingsClient,
		movieCache:     movieCache,
	}
}
