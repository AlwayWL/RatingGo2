package models

import (
	"errors"
	"strconv"
	"strings"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("rating already exists")
	ErrInvalid   = errors.New("invalid data")
	ErrLogin     = errors.New("invalid login or password")
)

type User struct {
	ID           int64
	Name         string
	Role         string
	PasswordHash string
}

type MovieDetails struct {
	Description string
	Photo       []byte
}

type Movie struct {
	Description string
	HasPhoto    bool
	ID          int64
	Title       string
	Year        int
	Sum         int64
	Count       int64
}

// Rating делит сумму баллов на число голосов и готовит текст для HTML.
func (movie Movie) Rating() string {
	if movie.Count == 0 {
		return "Пока нет оценок"
	}
	average := float64(movie.Sum) / float64(movie.Count)
	formatted := strconv.FormatFloat(average, 'f', 1, 64)
	return strings.Replace(formatted, ".", ",", 1)
}

// RatingSubmitted передаёт через Kafka ID голоса, ID фильма и балл.
type RatingSubmitted struct {
	EventID int64 `json:"event_id"`
	MovieID int64 `json:"movie_id"`
	Score   int32 `json:"score"`
}

// ValidScore разрешает только целые оценки от 1 до 5 включительно.
func ValidScore(score int32) bool {
	return score >= 1 && score <= 5
}
