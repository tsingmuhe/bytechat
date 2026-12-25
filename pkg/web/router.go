package web

import "net/http"

var _ Router = &ServeMux{}

type Router interface {
	Method(method, pattern string, h HandlerFunc, m ...MiddlewareFunc)

	Handle(pattern string, h HandlerFunc, m ...MiddlewareFunc)

	GET(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	HEAD(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	POST(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	PUT(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	PATCH(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	DELETE(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	CONNECT(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	OPTIONS(pattern string, h HandlerFunc, m ...MiddlewareFunc)
	TRACE(pattern string, h HandlerFunc, m ...MiddlewareFunc)
}

type ServeMux struct {
	mux *http.ServeMux
}

func NewServeMux() ServeMux {
	return ServeMux{
		mux: http.NewServeMux(),
	}
}

func (s ServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s ServeMux) Method(method, pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {

	})
}

func (s ServeMux) Handle(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method("", pattern, h, m...)
}

func (s ServeMux) GET(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodGet, pattern, h, m...)
}

func (s ServeMux) HEAD(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodHead, pattern, h, m...)
}

func (s ServeMux) POST(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodPost, pattern, h, m...)
}

func (s ServeMux) PUT(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodPut, pattern, h, m...)
}

func (s ServeMux) PATCH(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodPatch, pattern, h, m...)
}

func (s ServeMux) DELETE(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodDelete, pattern, h, m...)
}

func (s ServeMux) CONNECT(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodConnect, pattern, h, m...)
}

func (s ServeMux) OPTIONS(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodOptions, pattern, h, m...)
}

func (s ServeMux) TRACE(pattern string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodTrace, pattern, h, m...)
}
