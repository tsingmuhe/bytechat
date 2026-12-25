package bootstrap

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tsingmuhe/bytechat/internal/routes"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

type App struct {
	logger *slog.Logger
	router web.Router
}

func (app *App) Run(ctx context.Context, address string) error {
	svr := web.Server{Address: address, Logger: app.logger}
	if err := svr.Serve(ctx, app.router); err != nil {
		app.logger.Error("failed to serve", "error", err)
		return err
	}
	return nil
}

func Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	app := &App{
		router: web.NewServeMux(),
		logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}

	routes.API(app.router)

	return app.Run(ctx, ":8080")
}
