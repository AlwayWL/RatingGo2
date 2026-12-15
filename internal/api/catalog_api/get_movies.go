package catalog_api

import (
	"net/http"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// GET /. Показывает список фильмов и их рейтинги через шаблон index.
func (api *API) index(response http.ResponseWriter, request *http.Request, user models.User) {
	api.list(response, request, user, "index")
}

// GET /admin. Показывает администратору список фильмов и форму добавления.
func (api *API) admin(response http.ResponseWriter, request *http.Request, user models.User) {
	api.list(response, request, user, "admin")
}

// list получает фильмы для обеих страниц. Параметр name выбирает шаблон index или admin.
func (api *API) list(response http.ResponseWriter, request *http.Request, user models.User, name string) {
	movies, err := api.catalogService.Movies(request.Context())
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	render(response, http.StatusOK, name, page{User: user, Movies: movies})
}
