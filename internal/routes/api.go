package routes

import (
	"github.com/tsingmuhe/bytechat/internal/handlers"
	"github.com/tsingmuhe/bytechat/internal/routes/middlewares"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

func API(router web.Router) {
	router.GET("/", handlers.HelloWorld, middlewares.TestMiddleware)
}
