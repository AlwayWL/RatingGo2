package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database      DatabaseConfig `yaml:"database"`
	Kafka         KafkaConfig    `yaml:"kafka"`
	RedisAddr     string         `yaml:"redis_addr"`
	RatingsAddr   string         `yaml:"ratings_addr"`
	RatingsTarget string         `yaml:"ratings_target"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

// URL собирает строку подключения к PostgreSQL из настроек базы.
func (database DatabaseConfig) URL() string {
	databaseURL := url.URL{Scheme: "postgres", User: url.UserPassword(database.Username, database.Password),
		Host: net.JoinHostPort(database.Host, strconv.Itoa(database.Port)), Path: "/" + database.DBName}
	databaseURL.RawQuery = url.Values{"sslmode": {database.SSLMode}}.Encode()
	return databaseURL.String()
}

type KafkaConfig struct {
	Host                     string `yaml:"host"`
	Port                     int    `yaml:"port"`
	RatingSubmittedTopicName string `yaml:"rating_submitted_topic_name"`
}

// LoadConfig читает настройки из YAML. По умолчанию используется config.yaml.
func LoadConfig(filename string) (*Config, error) {
	if filename == "" {
		filename = "config.yaml"
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var settings Config
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to decode config: %w", err)
	}
	return &settings, nil
}
