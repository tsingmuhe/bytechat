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
	g := &routeGroup{
		mux:    s,
		prefix: path,
	}
	f(g)
	return g
}

func (s *ServeMux) mount(path string, h HandlerFunc) {
	//TODO implement me
	panic("implement me")
}

func (s *ServeMux) Handle(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.Method("", path, h, m...)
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

type routeGroup struct {
	mux         *ServeMux
	prefix      string
	middlewares []MiddlewareFunc
}

func (r *routeGroup) Use(m ...MiddlewareFunc) {
	r.middlewares = append(r.middlewares, m...)
}

func (r *routeGroup) Group(path string, f func(r Router)) Router {
	//TODO implement me
	panic("implement me")
}

func (r *routeGroup) Handle(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method("", path, h, m...)
}

func (r *routeGroup) Method(method, path string, h HandlerFunc, m ...MiddlewareFunc) {
	p := r.prefix + path

	middlewares := make([]MiddlewareFunc, 0, len(r.middlewares)+len(m))
	middlewares = append(middlewares, r.middlewares...)
	middlewares = append(middlewares, m...)

	r.mux.Method(method, p, h, middlewares...)
}

func (r *routeGroup) GET(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodGet, path, h, m...)
}

func (r *routeGroup) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodHead, path, h, m...)
}

func (r *routeGroup) POST(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodPost, path, h, m...)
}

func (r *routeGroup) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodPut, path, h, m...)
}

func (r *routeGroup) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodPatch, path, h, m...)
}

func (r *routeGroup) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodDelete, path, h, m...)
}

func (r *routeGroup) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodConnect, path, h, m...)
}

func (r *routeGroup) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodOptions, path, h, m...)
}

func (r *routeGroup) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.Method(http.MethodTrace, path, h, m...)
}

func (r *routeGroup) NotFound(h HandlerFunc) {
	//TODO implement me
	panic("implement me")
}

func (r *routeGroup) MethodNotAllowed(h HandlerFunc) {
	//TODO implement me
	panic("implement me")
}
