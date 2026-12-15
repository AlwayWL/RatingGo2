package ratings_client

import (
	"context"
	"time"

	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
)

// ListVoters отправляет ID фильма по gRPC и получает список ID пользователей.
func (client *Client) ListVoters(ctx context.Context, movieID int64) ([]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request := &ratingsProto.ListVotersRequest{MovieId: movieID}
	response, err := client.grpcClient.ListVoters(ctx, request)
	if err != nil {
		return nil, err
	}
	return response.GetUserIds(), nil
}
