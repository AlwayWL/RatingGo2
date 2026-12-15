package rating_consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

type processorFunc func(context.Context, []byte) error

func (process processorFunc) Handle(ctx context.Context, data []byte) error {
	return process(ctx, data)
}

type readerStub struct {
	fetch  func(context.Context) (kafka.Message, error)
	commit func(context.Context, ...kafka.Message) error
}

func (reader readerStub) FetchMessage(ctx context.Context) (kafka.Message, error) {
	return reader.fetch(ctx)
}

func (reader readerStub) CommitMessages(ctx context.Context, messages ...kafka.Message) error {
	return reader.commit(ctx, messages...)
}

func TestRetryBeforeFetchingNextMessage(test *testing.T) {
	ctx, cancel := context.WithTimeout(test.Context(), time.Second)
	defer cancel()
	var steps []string
	failed := errors.New("try again")
	message := kafka.Message{Offset: 19, Value: []byte("rating")}
	reader := readerStub{
		fetch: func(context.Context) (kafka.Message, error) {
			steps = append(steps, "fetch")
			if len(steps) == 1 {
				return kafka.Message{}, failed
			}
			return message, nil
		},
		commit: func(_ context.Context, messages ...kafka.Message) error {
			require.Equal(test, []kafka.Message{message}, messages)
			steps = append(steps, "commit")
			if len(steps) == 5 {
				return failed
			}
			cancel()
			return nil
		},
	}
	consumer := New(reader, processorFunc(func(_ context.Context, data []byte) error {
		require.Equal(test, message.Value, data)
		steps = append(steps, "apply")
		if len(steps) == 3 {
			return failed
		}
		return nil
	}), time.Millisecond)
	consumer.Consume(ctx)
	require.Equal(test, []string{"fetch", "fetch", "apply", "apply", "commit", "commit"}, steps)
}

func TestCancellationWhenApplyingAndFetching(test *testing.T) {
	for _, stage := range []string{"fetch", "apply", "commit"} {
		test.Run(stage, func(test *testing.T) {
			ctx, cancel := context.WithCancel(test.Context())
			defer cancel()
			failed := errors.New("stopped")
			reader := readerStub{
				fetch: func(context.Context) (kafka.Message, error) {
					if stage == "fetch" {
						cancel()
						return kafka.Message{}, failed
					}
					return kafka.Message{}, nil
				},
				commit: func(context.Context, ...kafka.Message) error {
					require.Equal(test, "commit", stage)
					cancel()
					return failed
				},
			}
			New(reader, processorFunc(func(context.Context, []byte) error {
				if stage == "apply" {
					cancel()
					return failed
				}
				return nil
			}), time.Hour).Consume(ctx)
		})
	}
}
