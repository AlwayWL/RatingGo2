package ratings_api

import (
	"context"

	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
)

// ListVoters принимает gRPC-запрос и возвращает каталогу ID проголосовавших.
func (server *Server) ListVoters(ctx context.Context, request *ratingsProto.ListVotersRequest) (*ratingsProto.ListVotersResponse, error) {
	ids, err := server.ratingsService.ListVoters(ctx, request.GetMovieId())
	if err != nil {
		return nil, rpcError(ctx, err)
	}
	return &ratingsProto.ListVotersResponse{UserIds: ids}, nil
}
