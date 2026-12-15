package config

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig(test *testing.T) {
	settings, err := LoadConfig("../config.docker.yaml")
	require.NoError(test, err)
	require.Equal(test, "kafka", settings.Kafka.Host)
	require.Equal(test, 9094, settings.Kafka.Port)
	require.Equal(test, "rating-submitted", settings.Kafka.RatingSubmittedTopicName)
	require.Equal(test, "ratings-service:50051", settings.RatingsTarget)
	require.Equal(test, "redis:6379", settings.RedisAddr)
	dsn, err := url.Parse(settings.Database.URL())
	require.NoError(test, err)
	require.Equal(test, "postgres:5432", dsn.Host)
	require.Equal(test, "disable", dsn.Query().Get("sslmode"))
	require.Equal(test, "/film_ratings", dsn.Path)

	dir := test.TempDir()
	_, err = LoadConfig(filepath.Join(dir, "missing.yaml"))
	require.ErrorContains(test, err, "read config")
	invalid := filepath.Join(dir, "invalid.yaml")
	require.NoError(test, os.WriteFile(invalid, []byte("database: ["), 0600))
	_, err = LoadConfig(invalid)
	require.ErrorContains(test, err, "decode config")
}
