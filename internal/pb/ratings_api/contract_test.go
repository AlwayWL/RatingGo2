package ratings_api

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func TestRatingWireContract(test *testing.T) {
	messages := []interface {
		proto.Message
		Reset()
		String() string
	}{
		&SubmitRatingRequest{UserId: 2, MovieId: 7, Score: 5},
		&SubmitRatingResponse{},
		&ListVotersRequest{MovieId: 7},
		&ListVotersResponse{UserIds: []int64{2, 3}},
	}
	for _, message := range messages {
		want := proto.Clone(message)
		wire, err := proto.Marshal(message)
		require.NoError(test, err)
		require.Equal(test, want.(interface{ String() string }).String(), message.String())
		message.Reset()
		require.NoError(test, proto.Unmarshal(wire, message))
		require.True(test, proto.Equal(want, message))
	}

	rpc := File_ratings_api_ratings_proto.Services().ByName("Ratings").Methods()
	require.Equal(test, 2, rpc.Len())
	require.Equal(test, "ratings.v1.SubmitRatingRequest", string(rpc.ByName("SubmitRating").Input().FullName()))
	require.Equal(test, "ratings.v1.ListVotersResponse", string(rpc.ByName("ListVoters").Output().FullName()))

	var server UnimplementedRatingsServer
	_, err := server.SubmitRating(test.Context(), &SubmitRatingRequest{})
	require.Equal(test, codes.Unimplemented, status.Code(err))
	_, err = server.ListVoters(test.Context(), &ListVotersRequest{})
	require.Equal(test, codes.Unimplemented, status.Code(err))
}

func TestMissingFieldsUseProtoDefaults(test *testing.T) {
	var submit *SubmitRatingRequest
	var submitResponse *SubmitRatingResponse
	var list *ListVotersRequest
	var response *ListVotersResponse
	require.Zero(test, submit.GetUserId())
	require.Zero(test, submit.GetMovieId())
	require.Zero(test, submit.GetScore())
	require.Zero(test, list.GetMovieId())
	require.Empty(test, response.GetUserIds())
	for _, message := range []proto.Message{submit, submitResponse, list, response} {
		require.False(test, message.ProtoReflect().IsValid())
	}
}
