package catalog_api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// render задаёт HTTP-статус и подставляет данные страницы в HTML-шаблон.
func render(response http.ResponseWriter, code int, name string, data page) {
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(code)
	if err := pages.ExecuteTemplate(response, name, data); err != nil {
		slog.Error("render HTML", "error", err)
	}
}

// serviceError выбирает HTTP-статус и текст страницы по ошибке сервиса.
func serviceError(response http.ResponseWriter, request *http.Request, user models.User, err error) {
	code, message := http.StatusServiceUnavailable, "Сервис временно недоступен. Попробуйте ещё раз."
	switch {
	case errors.Is(err, models.ErrInvalid):
		code, message = http.StatusBadRequest, "Проверьте введённые данные."
	case errors.Is(err, models.ErrNotFound):
		code, message = http.StatusNotFound, "Фильм не найден."
	case errors.Is(err, models.ErrDuplicate):
		code, message = http.StatusConflict, "Вы уже оценили этот фильм."
	default:
		slog.ErrorContext(request.Context(), "request failed", "error", err)
	}
	render(response, code, "message", page{User: user, Message: message})
}
