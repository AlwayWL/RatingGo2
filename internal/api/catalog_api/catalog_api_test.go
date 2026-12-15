package catalog_api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

type catalogStub struct {
	loginErr, listErr, movieErr, voteErr, addErr, voterErr error
	votes                                                  [][3]int64
	added                                                  string
	voterCalls                                             int
}

func (catalogMock *catalogStub) Login(_ context.Context, login, password string) (models.User, error) {
	if catalogMock.loginErr != nil {
		return models.User{}, catalogMock.loginErr
	}
	if password != "pass" {
		return models.User{}, models.ErrLogin
	}
	if login == "admin" {
		return models.User{ID: 1, Name: "Администратор", Role: "admin"}, nil
	}
	return models.User{ID: 2, Name: "Анна", Role: "user"}, nil
}

func (catalogMock *catalogStub) Movies(context.Context) ([]models.Movie, error) {
	return []models.Movie{{ID: 7, Title: "Полночный сеанс", Year: 2025, Sum: 4, Count: 1}}, catalogMock.listErr
}

func (catalogMock *catalogStub) Movie(_ context.Context, id int64) (models.Movie, error) {
	if catalogMock.movieErr != nil {
		return models.Movie{}, catalogMock.movieErr
	}
	if id != 7 {
		return models.Movie{}, models.ErrNotFound
	}
	return models.Movie{ID: 7, Title: "Полночный сеанс", Year: 2025, Sum: 4, Count: 1}, nil
}

func (catalogMock *catalogStub) Vote(_ context.Context, user, movie int64, score int32) error {
	if catalogMock.voteErr != nil {
		return catalogMock.voteErr
	}
	catalogMock.votes = append(catalogMock.votes, [3]int64{user, movie, int64(score)})
	return nil
}

func (catalogMock *catalogStub) AddMovie(_ context.Context, title string, year int, details models.MovieDetails) (models.Movie, error) {
	if catalogMock.addErr != nil {
		return models.Movie{}, catalogMock.addErr
	}
	catalogMock.added = title
	return models.Movie{ID: 8, Title: title, Year: year}, nil
}

func (catalogMock *catalogStub) Voters(context.Context, int64) ([]string, error) {
	catalogMock.voterCalls++
	return []string{"Анна", "Борис"}, catalogMock.voterErr
}

func request(handler http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	httpRequest := httptest.NewRequest(method, path, strings.NewReader(body))
	httpRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != nil {
		httpRequest.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httpRequest)
	return recorder
}

func loginAs(test *testing.T, handler http.Handler, user string) *http.Cookie {
	test.Helper()
	response := request(handler, "POST", "/login", url.Values{"login": {user}, "password": {"pass"}}.Encode(), nil)
	require.Equal(test, http.StatusSeeOther, response.Code)
	cookies := response.Result().Cookies()
	require.Len(test, cookies, 1)
	require.True(test, cookies[0].HttpOnly)
	require.Equal(test, http.SameSiteLaxMode, cookies[0].SameSite)
	return cookies[0]
}

func TestBrowserRolesAndSubmitConfirmation(test *testing.T) {
	catalogMock := &catalogStub{}
	handler := New(catalogMock).Handler(chi.NewRouter())
	require.Equal(test, http.StatusNoContent, request(handler, "GET", "/healthz", "", nil).Code)
	require.Contains(test, request(handler, "GET", "/login", "", nil).Body.String(), "Войти")
	require.Equal(test, "/login", request(handler, "GET", "/", "", nil).Header().Get("Location"))
	require.Equal(test, http.StatusUnauthorized, request(handler, "POST", "/login", "login=anna&password=no", nil).Code)
	require.Equal(test, http.StatusBadRequest, request(handler, "POST", "/login", "login=%ZZ", nil).Code)
	user := loginAs(test, handler, "anna")
	admin := loginAs(test, handler, "admin")

	require.Contains(test, request(handler, "GET", "/", "", user).Body.String(), "Полночный сеанс")
	card := request(handler, "GET", "/movies/7", "", user)
	require.Contains(test, card.Body.String(), "4,0")
	require.NotContains(test, card.Body.String(), "Кто голосовал?")
	require.Equal(test, http.StatusNotFound, request(handler, "GET", "/movies/999", "", user).Code)

	for _, path := range []string{"/admin", "/admin/movies/7/voters"} {
		require.Equal(test, http.StatusForbidden, request(handler, "GET", path, "", user).Code)
	}
	require.Equal(test, http.StatusForbidden, request(handler, "POST", "/admin/movies", "title=X&year=2025", user).Code)
	require.Empty(test, catalogMock.added)
	require.Zero(test, catalogMock.voterCalls)

	require.Equal(test, http.StatusBadRequest, request(handler, "POST", "/movies/7/vote", "score=%XX", user).Code)
	require.Equal(test, http.StatusBadRequest, request(handler, "POST", "/movies/7/vote", "score=4.5", user).Code)
	failed := errors.New("write or gRPC failed")
	catalogMock.voteErr = failed
	response := request(handler, "POST", "/movies/7/vote", "score=5", user)
	require.Equal(test, http.StatusServiceUnavailable, response.Code)
	require.NotContains(test, response.Body.String(), "Оценка сохранена")
	require.Empty(test, catalogMock.votes)
	catalogMock.voteErr = nil
	response = request(handler, "POST", "/movies/7/vote", "score=5&user_id=999", user)
	require.Equal(test, http.StatusCreated, response.Code)
	require.Contains(test, response.Body.String(), "Оценка сохранена")
	require.Equal(test, [][3]int64{{2, 7, 5}}, catalogMock.votes)
	catalogMock.voteErr = models.ErrDuplicate
	require.Equal(test, http.StatusConflict, request(handler, "POST", "/movies/7/vote", "score=5", user).Code)

	require.Contains(test, request(handler, "GET", "/admin", "", admin).Body.String(), "Добавить фильм")
	require.Equal(test, http.StatusBadRequest, request(handler, "POST", "/admin/movies", "title=%XX", admin).Code)
	require.Equal(test, http.StatusBadRequest, request(handler, "POST", "/admin/movies", "year=bad", admin).Code)
	require.Equal(test, http.StatusSeeOther, request(handler, "POST", "/admin/movies", "title=Premiere&year=2025", admin).Code)
	require.Equal(test, "Premiere", catalogMock.added)
	voters := request(handler, "GET", "/admin/movies/7/voters", "", admin)
	require.Equal(test, http.StatusOK, voters.Code)
	require.Contains(test, voters.Body.String(), "<li>Анна</li>")
	require.Contains(test, voters.Body.String(), "<li>Борис</li>")
	require.Equal(test, 1, catalogMock.voterCalls)

	require.Equal(test, http.StatusSeeOther, request(handler, "POST", "/logout", "", user).Code)
	require.Equal(test, "/login", request(handler, "GET", "/movies/7", "", user).Header().Get("Location"))
}

func TestHTTPFailuresAndExpiredSessions(test *testing.T) {
	catalogMock := &catalogStub{}
	api := New(catalogMock)
	handler := api.Handler(chi.NewRouter())
	admin := loginAs(test, handler, "admin")
	failed := errors.New("offline")
	catalogMock.listErr, catalogMock.voterErr, catalogMock.addErr, catalogMock.loginErr = failed, failed, failed, failed
	require.Equal(test, http.StatusServiceUnavailable, request(handler, "GET", "/", "", admin).Code)
	require.Equal(test, http.StatusServiceUnavailable, request(handler, "GET", "/admin/movies/7/voters", "", admin).Code)
	require.Equal(test, http.StatusServiceUnavailable, request(handler, "POST", "/admin/movies", "title=X&year=2025", admin).Code)
	require.Equal(test, http.StatusServiceUnavailable, request(handler, "POST", "/login", "login=anna&password=pass", nil).Code)
	require.Equal(test, http.StatusNotFound, request(handler, "GET", "/admin/movies/42/voters", "", admin).Code)

	crossSite := httptest.NewRequest("POST", "/admin/movies", strings.NewReader("title=X&year=2025"))
	crossSite.Header.Set("Sec-Fetch-Site", "cross-site")
	crossSite.AddCookie(admin)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, crossSite)
	require.Equal(test, http.StatusForbidden, recorder.Code)

	api.sessions.items[admin.Value] = session{until: time.Now().Add(-time.Hour)}
	api.sessions.start(models.User{ID: 2})
	require.NotContains(test, api.sessions.items, admin.Value)
	require.Equal(test, http.StatusSeeOther, request(handler, "GET", "/admin", "", admin).Code)
}

func TestDocsAvailableFromLogin(test *testing.T) {
	handler := New(nil).Handler(chi.NewRouter())
	require.Contains(test, request(handler, "GET", "/login", "", nil).Body.String(), `href="/docs/"`)
	response := request(handler, "GET", "/docs/", "", nil)
	require.Equal(test, http.StatusOK, response.Code)
	require.Contains(test, response.Body.String(), "SwaggerUIBundle")
	for _, asset := range []string{"openapi.json", "swagger-ui.css", "swagger-ui-bundle.js"} {
		result := request(handler, "GET", "/docs/"+asset, "", nil)
		require.Equal(test, http.StatusOK, result.Code)
		require.NotEmpty(test, result.Body.Bytes())
	}
	response = request(handler, "GET", "/docs/architecture", "", nil)
	require.Equal(test, http.StatusNotFound, response.Code)
}

func (catalogMock *catalogStub) UpdateDetails(context.Context, int64, models.MovieDetails) error {
	return nil
}

func (catalogMock *catalogStub) DeleteMovie(context.Context, int64) error { return nil }

func (catalogMock *catalogStub) Photo(context.Context, int64) ([]byte, error) {
	return nil, models.ErrNotFound
}
