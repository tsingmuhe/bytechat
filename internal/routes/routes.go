package routes

import (
	"github.com/tsingmuhe/bytechat/internal/handlers"
	"github.com/tsingmuhe/bytechat/pkg/web"
)

func Init(router web.Router) {
	router.Group("/api/v1", func(r web.Router) {
		r.GET("/hello", handlers.HelloWorld)
	})
}
