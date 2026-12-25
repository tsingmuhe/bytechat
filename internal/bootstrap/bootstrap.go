package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/tsingmuhe/bytechat/pkg/web"
)

type App struct {
	logger *slog.Logger
}

func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, world!\n")
}

func (app *App) Run(ctx context.Context, address string) error {
	svr := web.Server{Address: address, Logger: app.logger}
	if err := svr.Serve(ctx, app); err != nil {
		app.logger.Error("failed to serve", "error", err)
		return err
	}
	return nil
}

func Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	app := &App{
		logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}

	return app.Run(ctx, ":8080")
}
