package bootstrap

import (
	"time"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/AlwayWL/RatingGo/internal/clients/ratings_client"
	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
	"github.com/AlwayWL/RatingGo/internal/services/catalogService"
	"github.com/AlwayWL/RatingGo/internal/storage/redisstorage"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// InitCatalogService подключает к каталогу PostgreSQL, клиент gRPC и кэш Redis.
func InitCatalogService(settings *config.Config, storage catalogService.CatalogStorage) (*catalogService.CatalogService, func(), error) {
	connection, err := grpc.NewClient(settings.RatingsTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	redisClient := redis.NewClient(&redis.Options{
		Addr:                  settings.RedisAddr,
		DialTimeout:           200 * time.Millisecond,
		ReadTimeout:           200 * time.Millisecond,
		WriteTimeout:          200 * time.Millisecond,
		MaxRetries:            -1,
		ContextTimeoutEnabled: true,
	})
	grpcClient := ratingsProto.NewRatingsClient(connection)
	ratingsClient := ratings_client.NewClient(grpcClient)
	movieCache := redisstorage.New(redisClient)
	service := catalogService.New(storage, ratingsClient, movieCache)

	closeConnections := func() {
		_ = redisClient.Close()
		_ = connection.Close()
	}
	return service, closeConnections, nil
}
