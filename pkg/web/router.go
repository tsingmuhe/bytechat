package web

import (
	"net/http"
	"sync"
)

var _ Router = &ServeMux{}

type Router interface {
	Use(middleware ...MiddlewareFunc)

	Group(path string, f func(r Router)) Router

	Handle(path string, h HandlerFunc, m ...MiddlewareFunc)
	Method(method, path string, h HandlerFunc, m ...MiddlewareFunc)

	GET(path string, h HandlerFunc, m ...MiddlewareFunc)
	HEAD(path string, h HandlerFunc, m ...MiddlewareFunc)
	POST(path string, h HandlerFunc, m ...MiddlewareFunc)
	PUT(path string, h HandlerFunc, m ...MiddlewareFunc)
	PATCH(path string, h HandlerFunc, m ...MiddlewareFunc)
	DELETE(path string, h HandlerFunc, m ...MiddlewareFunc)
	CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc)
	OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc)
	TRACE(path string, h HandlerFunc, m ...MiddlewareFunc)

	NotFound(h HandlerFunc)
	MethodNotAllowed(h HandlerFunc)
}

type ServeMux struct {
	mux         *http.ServeMux
	contextPool sync.Pool
}

func NewServeMux() *ServeMux {
	s := new(ServeMux)

	s.mux = http.NewServeMux()
	s.contextPool.New = func() any {
		return newContext()
	}

	return s
}

func (s *ServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *ServeMux) Use(middleware ...MiddlewareFunc) {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) Group(path string, f func(r Router)) Router {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) Handle(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method("", path, h, m...)
}

func (s *ServeMux) Method(method, path string, h HandlerFunc, m ...MiddlewareFunc) {
	pattern := path
	if method != "" {
		pattern = method + " " + pattern
	}
	chain := applyMiddleware(h, m...)

	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		c := s.contextPool.Get().(*valueCtx)
		defer func() {
			s.contextPool.Put(c)
		}()

		chain(c, r, w)
	})
}

func (s *ServeMux) GET(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodGet, path, h, m...)
}

func (s *ServeMux) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodHead, path, h, m...)
}

func (s *ServeMux) POST(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodPost, path, h, m...)
}

func (s *ServeMux) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodPut, path, h, m...)
}

func (s *ServeMux) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodPatch, path, h, m...)
}

func (s *ServeMux) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodDelete, path, h, m...)
}

func (s *ServeMux) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodConnect, path, h, m...)
}

func (s *ServeMux) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodOptions, path, h, m...)
}

func (s *ServeMux) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method(http.MethodTrace, path, h, m...)
}

func (s *ServeMux) NotFound(h HandlerFunc) {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) MethodNotAllowed(h HandlerFunc) {
	//TODO implement me
	panic("implement me")
}
