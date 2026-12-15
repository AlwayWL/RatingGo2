package redisstorage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

type redisStub struct {
	values map[string]string
	ttl    time.Duration
	delErr error
}

func (redisMock *redisStub) Get(_ context.Context, key string) *redis.StringCmd {
	if value, ok := redisMock.values[key]; ok {
		return redis.NewStringResult(value, nil)
	}
	return redis.NewStringResult("", redis.Nil)
}

func (redisMock *redisStub) Set(_ context.Context, key string, value any, ttl time.Duration) *redis.StatusCmd {
	redisMock.values[key] = string(value.([]byte))
	redisMock.ttl = ttl
	return redis.NewStatusResult("OK", nil)
}

func (redisMock *redisStub) Del(_ context.Context, keys ...string) *redis.IntCmd {
	if redisMock.delErr != nil {
		return redis.NewIntResult(0, redisMock.delErr)
	}
	for _, key := range keys {
		delete(redisMock.values, key)
	}
	return redis.NewIntResult(int64(len(keys)), nil)
}

func TestCacheTTLAndInvalidation(test *testing.T) {
	ctx := test.Context()
	redisMock := &redisStub{values: make(map[string]string)}
	cache := New(redisMock)
	_, err := cache.Get(ctx, 7)
	require.ErrorIs(test, err, redis.Nil)
	movie := models.Movie{ID: 7, Title: "Полночный сеанс", Sum: 9, Count: 2}
	require.NoError(test, cache.Set(ctx, movie))
	require.Equal(test, 5*time.Minute, redisMock.ttl)
	require.Contains(test, redisMock.values, cache.movieKey(7))
	got, err := cache.Get(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, movie, got)
	redisMock.values[cache.movieKey(7)] = "{"
	_, err = cache.Get(ctx, 7)
	require.Error(test, err)
	require.NoError(test, cache.Delete(ctx, 7))
	_, err = cache.Get(ctx, 7)
	require.ErrorIs(test, err, redis.Nil)
}

func TestFailedDeleteMakesOldCardUnreachable(test *testing.T) {
	ctx := test.Context()
	backend := &redisStub{values: make(map[string]string)}
	cache := New(backend)
	require.NoError(test, cache.Set(ctx, models.Movie{ID: 7, Sum: 4, Count: 1}))
	backend.delErr = errors.New("connection lost")
	require.Error(test, cache.Delete(ctx, 7))
	_, err := cache.Get(ctx, 7)
	require.ErrorIs(test, err, redis.Nil)
}
