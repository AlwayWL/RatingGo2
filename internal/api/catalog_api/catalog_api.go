package catalog_api

import (
	"context"
	"embed"
	"html/template"
	"net/http"
	"strings"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/go-chi/chi/v5"
)

//go:embed templates/*.html
var views embed.FS

var pages = template.Must(template.ParseFS(views, "templates/*.html"))

// Catalog описывает методы сервиса каталога, доступные HTTP-обработчикам.
type Catalog interface {
	// Login проверяет данные для входа.  catalogService/login.go.
	Login(ctx context.Context, login, password string) (models.User, error)
	// Movies загружает весь список.  catalogService/get_movies.go.
	Movies(ctx context.Context) ([]models.Movie, error)
	// Movie получает одну карточку с учётом кэша.  catalogService/get_movie.go.
	Movie(ctx context.Context, movieID int64) (models.Movie, error)
	// Vote проверяет голос и вызывает сервис оценок.  catalogService/vote.go.
	Vote(ctx context.Context, userID, movieID int64, score int32) error
	// AddMovie проверяет и добавляет фильм.  catalogService/add_movie.go.
	AddMovie(ctx context.Context, title string, year int, details models.MovieDetails) (models.Movie, error)
	// UpdateDetails меняет описание и фото.  catalogService/edit_movie.go.
	UpdateDetails(ctx context.Context, movieID int64, details models.MovieDetails) error
	// DeleteMovie удаляет фильм и сбрасывает кэш.  catalogService/edit_movie.go.
	DeleteMovie(ctx context.Context, movieID int64) error
	// Photo загружает байты постера.  catalogService/edit_movie.go.
	Photo(ctx context.Context, movieID int64) ([]byte, error)
	// Voters находит имена проголосовавших.  catalogService/list_voters.go.
	Voters(ctx context.Context, movieID int64) ([]string, error)
}

type API struct {
	catalogService Catalog
	sessions       *sessions
}

type page struct {
	User    models.User
	Movies  []models.Movie
	Movie   models.Movie
	Names   []string
	Message string
}

// New создаёт HTTP-обработчики каталога и общее для них хранилище сессий.
func New(catalogService Catalog) *API {
	return &API{catalogService: catalogService, sessions: newSessions()}
}

// Handler связывает HTTP-методы и пути из Swagger с функциями этого пакета.
func (api *API) Handler(router chi.Router) http.Handler {
	// GET /healthz. Возвращает 204, если HTTP-сервер отвечает. Базу и кэш не проверяет.
	router.Get("/healthz", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})
	// GET /login. Показывает форму входа. Данные формы принимает POST /login.
	router.Get("/login", func(response http.ResponseWriter, _ *http.Request) {
		render(response, http.StatusOK, "login", page{})
	})
	registerSwagger(router)
	router.Post("/login", api.login)
	router.Post("/logout", api.logout)
	router.Get("/", api.requireRole("", api.index))
	router.Get("/movies/{id}", api.requireRole("", api.getMovie))
	router.Post("/movies/{id}/vote", api.requireRole("user", api.vote))
	router.Get("/admin", api.requireRole("admin", api.admin))
	router.Get("/movies/{id}/photo", api.requireRole("", api.photo))
	router.Post("/admin/movies/{id}/details", api.requireRole("admin", api.updateDetails))
	router.Post("/admin/movies/{id}/delete", api.requireRole("admin", api.deleteMovie))
	router.Post("/admin/movies", api.requireRole("admin", api.addMovie))
	router.Get("/admin/movies/{id}/voters", api.requireRole("admin", api.listVoters))
	return http.NewCrossOriginProtection().Handler(limitRequestSize(router))
}

// limitRequestSize ограничивает размер тела запроса и даёт больше места для постера.
func limitRequestSize(router http.Handler) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		limit := int64(8192)
		if request.Method == "POST" && strings.HasPrefix(request.URL.Path, "/admin/movies") {
			limit = (2 << 20) + (64 << 10)
		}
		request.Body = http.MaxBytesReader(response, request.Body, limit)
		router.ServeHTTP(response, request)
	}
}
