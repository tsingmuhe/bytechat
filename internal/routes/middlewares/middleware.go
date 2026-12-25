package middlewares

import (
	"fmt"
	"net/http"

	"github.com/tsingmuhe/bytechat/pkg/web"
)

func TestMiddleware(next web.HandlerFunc) web.HandlerFunc {
	return func(c web.Context, r *http.Request, w http.ResponseWriter) {
		fmt.Println("Test Middleware before")
		next(c, r, w)
		fmt.Println("Test Middleware after")
	}
}
