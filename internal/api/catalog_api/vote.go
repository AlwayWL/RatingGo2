package catalog_api

import (
	"net/http"
	"strconv"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// POST /movies/{id}/vote. Берёт балл из формы, ID фильма из URL, пользователя из сессии.
// После сохранения голоса возвращает 201. Средний балл обновляется отдельно через Kafka.
func (api *API) vote(response http.ResponseWriter, request *http.Request, user models.User) {
	if err := request.ParseForm(); err != nil {
		serviceError(response, request, user, models.ErrInvalid)
		return
	}
	scoreText := request.PostForm.Get("score")
	score, err := strconv.ParseInt(scoreText, 10, 32)
	if err != nil {
		serviceError(response, request, user, models.ErrInvalid)
		return
	}
	movieID := movieIDFromPath(request)
	userID := user.ID

	err = api.catalogService.Vote(request.Context(), userID, movieID, int32(score))
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	confirmation := page{User: user, Movie: models.Movie{ID: movieID}}
	render(response, http.StatusCreated, "confirmation", confirmation)
}
