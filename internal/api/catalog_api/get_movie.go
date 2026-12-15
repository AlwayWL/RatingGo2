package catalog_api

import (
	"net/http"
	"strconv"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/go-chi/chi/v5"
)

// movieIDFromPath переводит параметр {id} из URL в число. При ошибке возвращает 0.
func movieIDFromPath(request *http.Request) int64 {
	idText := chi.URLParam(request, "id")
	movieID, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		return 0
	}
	return movieID
}

// GET /movies/{id}. Загружает один фильм и показывает карточку со средним баллом.
func (api *API) getMovie(response http.ResponseWriter, request *http.Request, user models.User) {
	movieID := movieIDFromPath(request)
	movie, err := api.catalogService.Movie(request.Context(), movieID)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	render(response, http.StatusOK, "movie", page{User: user, Movie: movie})
}
