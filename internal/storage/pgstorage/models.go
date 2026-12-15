package pgstorage

import (
	"github.com/AlwayWL/RatingGo/internal/models"
)

// LEFT JOIN оставляет в списке фильмы без оценок. Для них COALESCE возвращает нули.
const selectMovies = `
 SELECT movie.id, movie.title, movie.release_year,
        COALESCE(totals.score_sum, 0), COALESCE(totals.vote_count, 0),
        movie.description, movie.photo IS NOT NULL
 FROM catalog.movies AS movie
 LEFT JOIN catalog.rating_totals AS totals ON totals.movie_id = movie.id
 WHERE NOT movie.deleted`

// scanMovie переносит столбцы одной строки SQL в поля структуры Movie.
func scanMovie(row interface{ Scan(...any) error }) (models.Movie, error) {
	var movie models.Movie
	err := row.Scan(&movie.ID, &movie.Title, &movie.Year, &movie.Sum, &movie.Count, &movie.Description, &movie.HasPhoto)
	return movie, missing(err)
}
