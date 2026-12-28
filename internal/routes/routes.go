package routes

import (
	"github.com/tsingmuhe/bytechat/internal/handlers"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

func API(h *handlers.Handler, router web.Router) web.Router {
	router.Group("/api/v1", func(r web.Router) {
		r.GET("/hello", h.HelloWorld)
	})

	return router
}
