package bootstrap

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tsingmuhe/bytechat/internal/config"
	"github.com/tsingmuhe/bytechat/internal/handlers"
	"github.com/tsingmuhe/bytechat/internal/routes"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

func Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg := config.Load()
	h := handlers.New()
	mux := web.NewServeMux()
	routes.API(h, mux)

	svr := web.Server{Address: cfg.Address, Logger: logger}
	if err := svr.Serve(ctx, mux); err != nil {
		logger.Error("failed to serve", "error", err)
		return err
	}

	return nil
}
