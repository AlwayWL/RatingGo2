package bootstrap

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/AlwayWL/RatingGo/config"
	"github.com/stretchr/testify/require"
)

func TestWithWorkerStopsBeforeReturning(test *testing.T) {
	stopped := make(chan struct{})
	failed := errors.New("could not serve")
	err := withWorker(test.Context(), func(ctx context.Context) {
		<-ctx.Done()
		close(stopped)
	}, func() error { return failed })
	require.ErrorIs(test, err, failed)
	select {
	case <-stopped:
	default:
		test.Fatal("worker was still running after serve returned")
	}
}

func TestServeStopsListenerAndPropagatesFailures(test *testing.T) {
	failed := errors.New("serve failed")
	stop := func() { test.Error("stop must only be called after cancellation") }
	start := func(net.Listener) error { return failed }
	require.Error(test, serve(test.Context(), "invalid-address", start, stop))

	err := serve(test.Context(), "127.0.0.1:0", start, stop)
	if netErr := new(net.OpError); errors.As(err, &netErr) {
		test.Skipf("loopback listen unavailable: %v", err)
	}
	require.ErrorIs(test, err, failed)
	ctx, cancel := context.WithTimeout(test.Context(), time.Second)
	defer cancel()
	stopped := make(chan struct{})
	err = serve(ctx, "127.0.0.1:0", func(net.Listener) error {
		cancel()
		<-stopped
		return nil
	}, func() { close(stopped) })
	require.NoError(test, err)
}

func TestDependencyWiringAndStartupFailure(test *testing.T) {
	settings, err := config.LoadConfig("../../config.yaml")
	require.NoError(test, err)
	catalog, closeCatalog, err := InitCatalogService(settings, nil)
	require.NoError(test, err)
	defer closeCatalog()
	require.NotNil(test, catalog)
	consumer, closeConsumer := InitRatingConsumer(settings.Kafka, InitRatingProcessor(catalog))
	require.NotNil(test, consumer)
	closeConsumer()

	ctx, cancel := context.WithCancel(test.Context())
	cancel()
	_, _, err = InitPGStorage(ctx, settings.Database)
	require.ErrorContains(test, err, "init catalog tables")
	_, _, err = InitRatingsStorage(ctx, settings.Database)
	require.ErrorContains(test, err, "init ratings tables")
	require.NotNil(test, InitCatalogAPI(catalog))
	require.NotNil(test, InitRatingsAPI(nil))
	_, closePublisher := InitRatingPublisher(settings.Kafka, nil)
	closePublisher()
}

func TestServerWiringReturnsListenerFailure(test *testing.T) {
	settings, err := config.LoadConfig("../../config.yaml")
	require.NoError(test, err)
	catalog, closeCatalog, err := InitCatalogService(settings, nil)
	require.NoError(test, err)
	defer closeCatalog()

	consumer, closeConsumer := InitRatingConsumer(settings.Kafka, InitRatingProcessor(catalog))
	defer closeConsumer()
	publisher, closePublisher := InitRatingPublisher(settings.Kafka, nil)
	defer closePublisher()
	// Reserve the fixed HTTP port so the startup-error path returns immediately.
	listener, err := net.Listen("tcp", ":8080")
	if err == nil {
		defer listener.Close()
	} else if !errors.Is(err, syscall.EADDRINUSE) {
		test.Skipf("cannot reserve local port: %v", err)
	}
	require.ErrorIs(test, AppRun(test.Context(), InitCatalogAPI(catalog), consumer), syscall.EADDRINUSE)
	require.Error(test, RatingsAppRun(test.Context(), "invalid-address", InitRatingsAPI(nil), publisher))
}
