package redisstorage

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strconv"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/redis/go-redis/v9"
)

// Commands описывает команды Redis, которые нужны кэшу карточек.
type Commands interface {
	// Get запрашивает значение ключа.
	Get(ctx context.Context, key string) *redis.StringCmd
	// Set записывает значение с заданным сроком хранения.
	Set(ctx context.Context, key string, value any, ttl time.Duration) *redis.StatusCmd
	// Del удаляет указанные ключи.
	Del(ctx context.Context, keys ...string) *redis.IntCmd
}

type Cache struct {
	redisClient Commands
	prefix      string
}

// New создаёт кэш со случайным префиксом ключей для этого запуска каталога.
func New(redisClient Commands) *Cache {
	return &Cache{redisClient: redisClient, prefix: rand.Text()}
}

// movieKey собирает ключ Redis из префикса и ID фильма.
func (cache *Cache) movieKey(movieID int64) string {
	return "film-ratings:" + cache.prefix + ":movie:" + strconv.FormatInt(movieID, 10)
}

// Get читает JSON из Redis и восстанавливает карточку фильма.
func (cache *Cache) Get(ctx context.Context, movieID int64) (models.Movie, error) {
	var movie models.Movie
	key := cache.movieKey(movieID)
	data, err := cache.redisClient.Get(ctx, key).Bytes()
	if err != nil {
		return movie, err
	}
	err = json.Unmarshal(data, &movie)
	return movie, err
}

// Set превращает карточку в JSON и сохраняет её в Redis
func (cache *Cache) Set(ctx context.Context, movie models.Movie) error {
	// Movie состоит из строк и целых чисел, которые всегда кодируются в JSON.
	data, _ := json.Marshal(movie)
	key := cache.movieKey(movie.ID)
	return cache.redisClient.Set(ctx, key, data, 5*time.Minute).Err()
}

// Delete удаляет ключ карточки. При сбое меняет префикс, чтобы не читать старые данные.
func (cache *Cache) Delete(ctx context.Context, movieID int64) error {
	key := cache.movieKey(movieID)
	err := cache.redisClient.Del(ctx, key).Err()
	if err != nil {
		// После обрыва связи старые карточки становятся недоступны и исчезают по TTL.
		// Общий замок CatalogService.cacheLock защищает смену префикса.
		cache.prefix = rand.Text()
	}
	return err
}
