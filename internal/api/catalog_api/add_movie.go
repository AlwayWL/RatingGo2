package catalog_api

import (
	"net/http"
	"strconv"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// POST /admin/movies. Читает форму нового фильма и после добавления открывает админку.
func (api *API) addMovie(response http.ResponseWriter, request *http.Request, user models.User) {
	details, err := readDetails(request)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	year, err := strconv.Atoi(request.PostForm.Get("year"))
	if err != nil {
		serviceError(response, request, user, models.ErrInvalid)
		return
	}
	title := request.PostForm.Get("title")
	_, err = api.catalogService.AddMovie(request.Context(), title, year, details)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	http.Redirect(response, request, "/admin", http.StatusSeeOther)
}
