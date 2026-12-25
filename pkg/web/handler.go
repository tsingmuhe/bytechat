package web

import (
	"net/http"
	"slices"
)

type HandlerFunc func(c Context, r *http.Request, w http.ResponseWriter)

type MiddlewareFunc func(next HandlerFunc) HandlerFunc

func applyMiddleware(h HandlerFunc, middleware ...MiddlewareFunc) HandlerFunc {
	for _, m := range slices.Backward(middleware) {
		h = m(h)
	}
	return h
}

func (HandlerFunc) ServeHTTP(http.ResponseWriter, *http.Request) {
}
