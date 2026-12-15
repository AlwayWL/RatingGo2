package ratings_client

import (
	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
)

type Client struct {
	grpcClient ratingsProto.RatingsClient
}

// NewClient оборачивает сгенерированный gRPC-клиент для вызовов из каталога.
func NewClient(grpcClient ratingsProto.RatingsClient) *Client {
	return &Client{grpcClient: grpcClient}
}
