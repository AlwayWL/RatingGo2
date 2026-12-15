package bootstrap

import (
	"context"
	"log/slog"
	"net"
)

// При отмене контекста останавливаем gRPC и ждём освобождения порта.
func serve(ctx context.Context, address string, start func(net.Listener) error, stop func()) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	slog.InfoContext(ctx, "listening", "address", listener.Addr())
	done := make(chan error, 1)
	go func() { done <- start(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		stop()
		<-done
		return nil
	}
}

// Вторая горутина работает до остановки сервера. Только затем можно закрывать подключения.
func withWorker(ctx context.Context, worker func(context.Context), runServer func() error) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		worker(ctx)
	}()
	err := runServer()
	cancel()
	<-done
	return err
}
