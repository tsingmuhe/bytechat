package routes

import (
	"github.com/tsingmuhe/bytechat/internal/handlers"
	"github.com/tsingmuhe/bytechat/internal/routes/middlewares"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

func API(router web.Router) {
	router.GET("/hello", handlers.HelloWorld, middlewares.TestMiddleware)

	router.Use(middlewares.TestMiddleware)

	router.Group("/users", func(r web.Router) {
		r.Use(middlewares.TestMiddleware)

		r.ANY("")
		r.Handle()
		r.Group()
		r.GET()

		r.Group("/dad", func(r web.Router) {
			r.Use(middlewares.TestMiddleware)

			r.GET()
		})
	})

}
