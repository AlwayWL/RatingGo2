package catalog_api

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// readDetails читает описание и необязательное фото при создании или изменении фильма.
func readDetails(request *http.Request) (models.MovieDetails, error) {
	var details models.MovieDetails
	contentType := request.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := request.ParseMultipartForm(3 << 20); err != nil {
			return details, models.ErrInvalid
		}
		photo, err := readPhoto(request)
		if err != nil {
			return details, err
		}
		details.Photo = photo
	} else if err := request.ParseForm(); err != nil {
		return details, models.ErrInvalid
	}
	details.Description = strings.TrimSpace(request.PostForm.Get("description"))
	return details, nil
}

// readPhoto проверяет формат, размер файла и число пикселей. Без файла возвращает nil.
func readPhoto(request *http.Request) ([]byte, error) {
	file, _, err := request.FormFile("photo")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, nil
	}
	if err != nil {
		return nil, models.ErrInvalid
	}
	defer file.Close()

	const maxBytes = 2 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil || len(data) > maxBytes {
		return nil, models.ErrInvalid
	}

	// Проверяем размеры до декодирования, чтобы не выделять память под огромный снимок.
	imageInfo, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || int64(imageInfo.Width)*int64(imageInfo.Height) > 16000000 {
		return nil, models.ErrInvalid
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return nil, models.ErrInvalid
	}
	return data, nil
}

// POST /admin/movies/{id}/details. Сохраняет изменения и перенаправляет на карточку фильма.
func (api *API) updateDetails(response http.ResponseWriter, request *http.Request, user models.User) {
	details, err := readDetails(request)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	movieID := movieIDFromPath(request)
	err = api.catalogService.UpdateDetails(request.Context(), movieID, details)
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	http.Redirect(response, request, "/movies/"+strconv.FormatInt(movieID, 10), http.StatusSeeOther)
}

// POST /admin/movies/{id}/delete. Удаляет фильм вместе с оценками и возвращает в админку.
func (api *API) deleteMovie(response http.ResponseWriter, request *http.Request, user models.User) {
	if err := api.catalogService.DeleteMovie(request.Context(), movieIDFromPath(request)); err != nil {
		serviceError(response, request, user, err)
		return
	}
	http.Redirect(response, request, "/admin", http.StatusSeeOther)
}

// GET /movies/{id}/photo. Отдаёт саму картинку с её типом. Если фото нет, возвращает 404.
func (api *API) photo(response http.ResponseWriter, request *http.Request, user models.User) {
	data, err := api.catalogService.Photo(request.Context(), movieIDFromPath(request))
	if err != nil {
		serviceError(response, request, user, err)
		return
	}
	response.Header().Set("Content-Type", http.DetectContentType(data))
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.Header().Set("Cache-Control", "private, no-store")
	response.Write(data)
}
