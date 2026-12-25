package web

import "net/http"

type HandlerFunc func(c Context, r *http.Request, w http.ResponseWriter)

type MiddlewareFunc func(next HandlerFunc) HandlerFunc

type ServerHandler struct {
}

func (h *ServerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	//TODO implement me
	panic("implement me")
}
