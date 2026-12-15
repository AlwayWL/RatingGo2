package ratings_api

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/AlwayWL/RatingGo/internal/clients/ratings_client"
	"github.com/AlwayWL/RatingGo/internal/models"
	ratingsProto "github.com/AlwayWL/RatingGo/internal/pb/ratings_api"
	"github.com/AlwayWL/RatingGo/internal/services/ratingsService"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type store struct {
	saved int
	err   error
}

func (storageMock *store) SaveRating(_ context.Context, user, movie int64, score int32) error {
	if storageMock.err != nil {
		return storageMock.err
	}
	if user != 2 || movie != 7 || score != 5 {
		return models.ErrInvalid
	}
	if storageMock.saved != 0 {
		return models.ErrDuplicate
	}
	storageMock.saved++
	return nil
}

func (storageMock *store) Voters(_ context.Context, movie int64) ([]int64, error) {
	if movie != 7 {
		return nil, models.ErrNotFound
	}
	return []int64{2}, nil
}

func TestClientAndServerOverGRPC(test *testing.T) {
	ctx := test.Context()
	db := &store{}
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		return next(ctx, req)
	}))
	ratingsProto.RegisterRatingsServer(server, New(ratingsService.New(db)))
	go func() { _ = server.Serve(listener) }()
	test.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///ratings", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	require.NoError(test, err)
	test.Cleanup(func() { _ = conn.Close() })
	client := ratings_client.NewClient(ratingsProto.NewRatingsClient(conn))

	require.ErrorIs(test, client.SubmitRating(ctx, 2, 7, 0), models.ErrInvalid)
	require.NoError(test, client.SubmitRating(ctx, 2, 7, 5))
	require.ErrorIs(test, client.SubmitRating(ctx, 2, 7, 5), models.ErrDuplicate)
	ids, err := client.ListVoters(ctx, 7)
	require.NoError(test, err)
	require.Equal(test, []int64{2}, ids)
	_, err = client.ListVoters(ctx, 0)
	require.Equal(test, codes.InvalidArgument, status.Code(err))
	_, err = client.ListVoters(ctx, 999)
	require.Equal(test, codes.Internal, status.Code(err))
	db.err = errors.New("database down")
	require.Equal(test, codes.Internal, status.Code(client.SubmitRating(ctx, 2, 7, 5)))
}
