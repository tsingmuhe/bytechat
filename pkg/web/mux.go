package web

import (
	"net/http"
	"sync"
)

type ServeMux struct {
	parent *ServeMux

	tree routingNode

	middlewares []MiddlewareFunc
	chain       HandlerFunc

	notFoundHandler         HandlerFunc
	methodNotAllowedHandler HandlerFunc

	contextPool sync.Pool
}

func NewServeMux() *ServeMux {
	mux := new(ServeMux)

	mux.tree = routingNode{}
	mux.contextPool.New = func() any {
		return newContext()
	}

	return mux
}

func (s *ServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) Use(m ...MiddlewareFunc) {
	s.middlewares = append(s.middlewares, m...)
}

func (s *ServeMux) Group(path string, f func(r Router)) Router {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) Handle(path string, h HandlerFunc, m ...MiddlewareFunc) {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) Method(method, path string, h HandlerFunc, m ...MiddlewareFunc) {
	//TODO implement me
	panic("implement me")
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
