package bootstrap

import (
	"context"
	"log/slog"

	"net/http"
	"time"

	"github.com/AlwayWL/RatingGo/internal/api/catalog_api"
	"github.com/AlwayWL/RatingGo/internal/api/ratings_api"
	"github.com/AlwayWL/RatingGo/internal/consumer/rating_consumer"
	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
	"github.com/AlwayWL/RatingGo/internal/producer"
	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
)

// Каталог принимает HTTP-запросы и параллельно читает оценки из Kafka.
func AppRun(ctx context.Context, api *catalog_api.API, ratingConsumer *rating_consumer.Consumer) error {
	return withWorker(ctx, ratingConsumer.Consume, func() error {
		return runHTTPServer(api)
	})
}

// Сервис оценок слушает gRPC и параллельно публикует события из outbox.
func RatingsAppRun(ctx context.Context, address string, api *ratings_api.Server, publisher *producer.Publisher) error {
	return withWorker(ctx, func(ctx context.Context) {
		publisher.Run(ctx, 200*time.Millisecond)
	}, func() error {
		return runGRPCServer(ctx, address, api)
	})
}

// runGRPCServer регистрирует методы Ratings и запускает приём вызовов от каталога.
func runGRPCServer(ctx context.Context, address string, api *ratings_api.Server) error {
	server := grpc.NewServer()
	ratingsProto.RegisterRatingsServer(server, api)
	return serve(ctx, address, server.Serve, server.Stop)
}

// runHTTPServer регистрирует маршруты chi и запускает HTTP на порту 8080 внутри контейнера.
func runHTTPServer(api *catalog_api.API) error {
	router := api.Handler(chi.NewRouter())
	slog.Info("Каталог слушает HTTP на :8080")
	return http.ListenAndServe(":8080", router)
}
