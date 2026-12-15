package bootstrap

import (
	"github.com/AlwayWL/RatingGo/internal/api/catalog_api"
	"github.com/AlwayWL/RatingGo/internal/services/catalogService"
)

// InitCatalogAPI передаёт сервис каталога HTTP-обработчикам.
func InitCatalogAPI(service *catalogService.CatalogService) *catalog_api.API {
	return catalog_api.New(service)
}
