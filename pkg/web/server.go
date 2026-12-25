package web

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

type Server struct {
	Address         string
	GracefulTimeout time.Duration
	Logger          *slog.Logger
}

func (s Server) Serve(ctx context.Context, h http.Handler) error {
	var logger *slog.Logger
	if s.Logger != nil {
		logger = s.Logger
	} else {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}

	server := http.Server{
		Handler:     h,
		ReadTimeout: 30 * time.Second,
		ErrorLog:    slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.Address)
	if err != nil {
		return err
	}

	logger.Info("http server started", "address", listener.Addr().String())

	wg := sync.WaitGroup{}
	defer wg.Wait()

	shutdownCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	wg.Go(func() {
		gracefulShutdown(shutdownCtx, s.GracefulTimeout, &server, logger)
	})

	err = server.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func gracefulShutdown(shutdownCtx context.Context, gracefulTimeout time.Duration, server *http.Server, logger *slog.Logger) {
	<-shutdownCtx.Done()

	timeout := gracefulTimeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	waitShutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := server.Shutdown(waitShutdownCtx); err != nil {
		logger.Error("failed to shut down http server within given timeout", "timeout", timeout, "error", err)
		return
	}

	logger.Info("http server stopped")
}
