package producer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/AlwayWL/RatingGo/internal/models"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

type outboxStub struct {
	event            models.RatingSubmitted
	nextErr, markErr error
	sent             []int64
}

func (outbox *outboxStub) NextEvent(context.Context) (models.RatingSubmitted, error) {
	return outbox.event, outbox.nextErr
}

func (outbox *outboxStub) MarkSent(_ context.Context, id int64) error {
	if outbox.markErr != nil {
		return outbox.markErr
	}
	outbox.sent = append(outbox.sent, id)
	outbox.nextErr = models.ErrNotFound
	return nil
}

type writerFunc func(context.Context, ...kafka.Message) error

func (writeMessages writerFunc) WriteMessages(ctx context.Context, messages ...kafka.Message) error {
	return writeMessages(ctx, messages...)
}

func TestSendNextRetriesSameEventUntilMarked(test *testing.T) {
	fail := errors.New("dependency failed")
	outbox := &outboxStub{event: models.RatingSubmitted{EventID: 31, MovieID: 7, Score: 5}, nextErr: fail}
	var sent []kafka.Message
	writeErr := fail
	publisher := New(outbox, writerFunc(func(_ context.Context, messages ...kafka.Message) error {
		if writeErr != nil {
			return writeErr
		}
		sent = append(sent, messages...)
		return nil
	}))
	ctx := test.Context()
	require.ErrorIs(test, publisher.SendNext(ctx), fail)
	outbox.nextErr = nil
	require.ErrorIs(test, publisher.SendNext(ctx), fail)
	require.Empty(test, outbox.sent)
	writeErr = nil
	outbox.markErr = fail
	require.ErrorIs(test, publisher.SendNext(ctx), fail)
	require.Empty(test, outbox.sent)
	outbox.markErr = nil
	require.NoError(test, publisher.SendNext(ctx))
	require.NoError(test, publisher.SendNext(ctx))
	require.Equal(test, []int64{31}, outbox.sent)
	require.Len(test, sent, 2)
	require.Equal(test, sent[0], sent[1])
	require.Equal(test, "7", string(sent[0].Key))
	var event models.RatingSubmitted
	require.NoError(test, json.Unmarshal(sent[0].Value, &event))
	require.Equal(test, outbox.event, event)
}

func TestRunRetries(test *testing.T) {
	ctx, cancel := context.WithTimeout(test.Context(), time.Second)
	defer cancel()
	calls := 0
	outbox := &outboxStub{event: models.RatingSubmitted{EventID: 1, MovieID: 7, Score: 1}}
	publisher := New(outbox, writerFunc(func(context.Context, ...kafka.Message) error {
		calls++
		if calls == 1 {
			return errors.New("no broker")
		}
		cancel()
		return nil
	}))
	publisher.Run(ctx, time.Millisecond)
	require.Equal(test, 2, calls)
	require.Equal(test, []int64{1}, outbox.sent)
}
