package catalog_api

import (
	"net/http"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// GET /admin/movies/{id}/voters. Загружает фильм и показывает имена проголосовавших.
func (api *API) listVoters(response http.ResponseWriter, request *http.Request, user models.User) {
	movieID := movieIDFromPath(request)
	movie, err := api.catalogService.Movie(request.Context(), movieID)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	names, err := api.catalogService.Voters(request.Context(), movie.ID)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	render(response, http.StatusOK, "voters", page{User: user, Movie: movie, Names: names})
}
