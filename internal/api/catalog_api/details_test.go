package catalog_api

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

type detailsStub struct {
	catalogStub
	details models.MovieDetails
	deleted bool
}

func (storageMock *detailsStub) UpdateDetails(_ context.Context, _ int64, details models.MovieDetails) error {
	storageMock.details = details
	return nil
}

func (storageMock *detailsStub) DeleteMovie(context.Context, int64) error {
	storageMock.deleted = true
	return nil
}

func (storageMock *detailsStub) Photo(context.Context, int64) ([]byte, error) {
	return storageMock.details.Photo, nil
}

func TestAdminEditsAndDeletesMovie(test *testing.T) {
	store := &detailsStub{}
	handler := New(store).Handler(chi.NewRouter())
	user := loginAs(test, handler, "anna")
	admin := loginAs(test, handler, "admin")
	edit := "/admin/movies/7/details"
	remove := "/admin/movies/7/delete"
	for _, path := range []string{edit, remove} {
		require.Equal(test, 403, request(handler, "POST", path, "description=x", user).Code)
	}
	require.Empty(test, store.details.Description)
	require.False(test, store.deleted)
	upload := func(data []byte) int {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		require.NoError(test, form.WriteField("description", "Ночной сеанс"))
		file, err := form.CreateFormFile("photo", "poster.png")
		require.NoError(test, err)
		_, err = file.Write(data)
		require.NoError(test, err)
		require.NoError(test, form.Close())
		req := httptest.NewRequest("POST", edit, &body)
		req.AddCookie(admin)
		req.Header.Set("Content-Type", form.FormDataContentType())
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		return recorder.Code
	}
	require.Equal(test, 400, upload([]byte("not an image")))
	var photo bytes.Buffer
	require.NoError(test, png.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 2, 2))))
	require.Equal(test, 303, upload(photo.Bytes()))
	require.Equal(test, "Ночной сеанс", store.details.Description)
	got := request(handler, "GET", "/movies/7/photo", "", user)
	require.Equal(test, http.StatusOK, got.Code)
	require.Equal(test, "image/png", got.Header().Get("Content-Type"))
	require.Equal(test, photo.Bytes(), got.Body.Bytes())
	require.Equal(test, 303, request(handler, "POST", remove, "", admin).Code)
	require.True(test, store.deleted)
}
