package catalogService

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// AddMovie проверяет название, год и длину описания перед записью фильма.
func (service *CatalogService) AddMovie(ctx context.Context, title string, year int, details models.MovieDetails) (models.Movie, error) {
	title = strings.TrimSpace(title)
	invalidTitle := title == "" || utf8.RuneCountInString(title) > 120
	invalidYear := year < 1888 || year > 2100
	descriptionTooLong := utf8.RuneCountInString(details.Description) > 4000
	if invalidTitle || invalidYear || descriptionTooLong {
		return models.Movie{}, models.ErrInvalid
	}
	return service.catalogStorage.AddMovie(ctx, title, year, details)
}
