package catalog_api

import (
	"crypto/rand"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
)

const cookieName = "simple_film_session"
const sessionTTL = 8 * time.Hour

type session struct {
	user  models.User
	until time.Time
}

type sessions struct {
	mu    sync.Mutex
	items map[string]session
}

// newSessions создаёт пустое хранилище сессий в памяти каталога.
func newSessions() *sessions {
	return &sessions{items: make(map[string]session)}
}

// start создаёт токен и связывает его с пользователем на время сессии.
func (sessionStore *sessions) start(user models.User) string {
	sessionStore.mu.Lock()
	defer sessionStore.mu.Unlock()
	now := time.Now()
	for token, entry := range sessionStore.items {
		if now.After(entry.until) {
			delete(sessionStore.items, token)
		}
	}
	token := rand.Text()
	sessionStore.items[token] = session{user: user, until: now.Add(sessionTTL)}
	return token
}

// user ищет пользователя по токену и проверяет, не истекла ли сессия.
func (sessionStore *sessions) user(token string) (models.User, bool) {
	sessionStore.mu.Lock()
	defer sessionStore.mu.Unlock()
	entry, exists := sessionStore.items[token]
	if !exists || time.Now().After(entry.until) {
		delete(sessionStore.items, token)
		return models.User{}, false
	}
	return entry.user, true
}

// end удаляет сессию по токену. Учётная запись остаётся в базе.
func (sessionStore *sessions) end(token string) {
	sessionStore.mu.Lock()
	defer sessionStore.mu.Unlock()
	delete(sessionStore.items, token)
}

// sessionToken читает токен из cookie запроса. Без cookie возвращает пустую строку.
func sessionToken(request *http.Request) string {
	cookie, err := request.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// setSession отправляет браузеру cookie с токеном. При выходе просит удалить её.
func setSession(response http.ResponseWriter, request *http.Request, token string, maxAge int) {
	http.SetCookie(response, &http.Cookie{Name: cookieName, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: request.TLS != nil, MaxAge: maxAge})
}

// POST /login. Передаёт логин и пароль на проверку и при успехе создаёт сессию.
func (api *API) login(response http.ResponseWriter, request *http.Request) {
	if err := request.ParseForm(); err != nil {
		render(response, http.StatusBadRequest, "login", page{Message: "Проверьте введённые данные."})
		return
	}
	login := request.PostForm.Get("login")
	password := request.PostForm.Get("password")
	user, err := api.catalogService.Login(request.Context(), login, password)
	if errors.Is(err, models.ErrLogin) {
		render(response, http.StatusUnauthorized, "login", page{Message: "Неверный логин или пароль."})
		return
	}
	if err != nil {
		serviceError(response, request, models.User{}, err)
		return
	}
	api.sessions.end(sessionToken(request))
	token := api.sessions.start(user)
	setSession(response, request, token, int(sessionTTL/time.Second))
	http.Redirect(response, request, "/", http.StatusSeeOther)
}

// POST /logout. Завершает сессию, удаляет cookie и перенаправляет на форму входа.
func (api *API) logout(response http.ResponseWriter, request *http.Request) {
	api.sessions.end(sessionToken(request))
	setSession(response, request, "", -1)
	http.Redirect(response, request, "/login", http.StatusSeeOther)
}

type userHandler func(response http.ResponseWriter, request *http.Request, user models.User)

// requireRole проверяет сессию и роль перед вызовом обработчика.
// Пустая роль разрешает доступ любому вошедшему пользователю.
func (api *API) requireRole(role string, handler userHandler) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		token := sessionToken(request)
		user, loggedIn := api.sessions.user(token)
		if !loggedIn {
			http.Redirect(response, request, "/login", http.StatusSeeOther)
			return
		}
		if role != "" && user.Role != role {
			render(response, http.StatusForbidden, "message", page{User: user, Message: "Доступ запрещён."})
			return
		}
		handler(response, request, user)
	}
}
