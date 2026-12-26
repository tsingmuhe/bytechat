package web

import (
	"net/http"
	"slices"
)

type HandlerFunc func(c Context, r *http.Request, w http.ResponseWriter)

type MiddlewareFunc func(next HandlerFunc) HandlerFunc

func applyMiddlewares(h HandlerFunc, middlewares ...MiddlewareFunc) HandlerFunc {
	for _, m := range slices.Backward(middlewares) {
		h = m(h)
	}
	return h
}
