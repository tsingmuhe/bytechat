package bootstrap

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/tsingmuhe/bytechat/internal/config"
	"github.com/tsingmuhe/bytechat/internal/routes"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

type App struct {
	addr string
	mux  *web.ServeMux
}

func (a *App) Group(prefix string, f func(r web.Router)) {
	a.mux.Group(prefix, f)
}

func (a *App) Use(m ...web.MiddlewareFunc) {
	a.mux.Use(m...)
}

func (a *App) GET(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.GET(path, h, m...)
}

func (a *App) HEAD(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.HEAD(path, h, m...)
}

func (a *App) POST(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.POST(path, h, m...)
}

func (a *App) PUT(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.PUT(path, h, m...)
}

func (a *App) PATCH(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.PATCH(path, h, m...)
}

func (a *App) DELETE(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.DELETE(path, h, m...)
}

func (a *App) CONNECT(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.CONNECT(path, h, m...)
}

func (a *App) OPTIONS(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.OPTIONS(path, h, m...)
}

func (a *App) TRACE(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.TRACE(path, h, m...)
}

func (a *App) Any(path string, h web.HandlerFunc, m ...web.MiddlewareFunc) {
	a.mux.Any(path, h, m...)
}

func (a *App) Serve() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return a.ServeWithContext(ctx)
}

func (a *App) ServeWithContext(ctx context.Context) error {
	svr := web.Server{Address: a.addr, Logger: logger}
	if err := svr.Serve(ctx, mux); err != nil {
		logger.Error("failed to serve", "error", err)
		return err
	}
	return nil
}

func New(config config.Config) *App {
	return &App{
		addr: ":8080",
		mux:  web.NewServeMux(),
	}
}

func Run() error {
	cfg := config.Load()

	app := New(cfg)

	routes.Init(app)

	return app.Serve()
}
