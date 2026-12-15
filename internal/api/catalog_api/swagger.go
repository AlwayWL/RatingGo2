package catalog_api

import (
	_ "embed"
	"net/http"

	"github.com/go-chi/chi/v5"
	swaggerFiles "github.com/swaggo/files"
)

//go:embed openapi.json
var openAPI []byte

//go:embed swagger.html
var swaggerPage []byte

// registerSwagger подключает Swagger UI, описание запросов и файлы интерфейса.
func registerSwagger(router chi.Router) {
	// GET /docs/. Отдаёт HTML-страницу Swagger UI.
	router.Get("/docs/", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		response.Write(swaggerPage)
	})
	// GET /docs/openapi.json. Отдаёт список операций и параметры для форм Swagger UI.
	router.Get("/docs/openapi.json", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		response.Write(openAPI)
	})
	assets := http.StripPrefix("/docs", swaggerFiles.NewHandler())
	router.Get("/docs/swagger-ui.css", assets.ServeHTTP)
	router.Get("/docs/swagger-ui-bundle.js", assets.ServeHTTP)
}
