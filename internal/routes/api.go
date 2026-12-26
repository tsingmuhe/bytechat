package routes

import (
	"github.com/tsingmuhe/bytechat/internal/handlers"
	"github.com/tsingmuhe/bytechat/internal/routes/middlewares"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

func API(router web.Router) {
	router.Use(middlewares.TestMiddleware)

	router.Group("/api/v1", func(r web.Router) {
		r.GET("/hello", handlers.HelloWorld)
	})
}
