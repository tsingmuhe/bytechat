package web

import (
	"log/slog"
	"net/http"
	"slices"
	"sync"
)

type ServeMux struct {
	tree map[string]HandlerFunc

	middlewares []MiddlewareFunc
	chain       HandlerFunc

	notFoundHandler         HandlerFunc
	methodNotAllowedHandler HandlerFunc

	logger      *slog.Logger
	contextPool sync.Pool
}

func NewServeMux() *ServeMux {
	mux := new(ServeMux)

	mux.tree = make(map[string]HandlerFunc)
	mux.contextPool.New = func() any {
		return newContext(mux)
	}

	return mux
}

func (s *ServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c := s.contextPool.Get().(*valueCtx)
	defer func() {
		s.contextPool.Put(c)
	}()

	c.Reset()

	c.handler = s.findHandler(r)
	if s.chain == nil {
		c.handler(c, r, w)
	} else {
		s.chain(c, r, w)
	}
}

func (s *ServeMux) findHandler(r *http.Request) HandlerFunc {
	method := r.Method
	escapedPath := r.URL.EscapedPath()
	path := escapedPath
	key := method + " " + path
	return s.tree[key]
}

func (s *ServeMux) Use(m ...MiddlewareFunc) {
	s.middlewares = append(s.middlewares, m...)
	s.buildChain()
}

func (s *ServeMux) buildChain() {
	dispatch := func(c Context, r *http.Request, w http.ResponseWriter) {
		c.(*valueCtx).handler(c, r, w)
	}
	s.chain = applyMiddlewares(dispatch, s.middlewares...)
}

func (s *ServeMux) Group(path string, f func(r Router)) {
	g := &routeGroup{
		mux:    s,
		prefix: path,
	}
	f(g)
}

func (s *ServeMux) method(method, path string, handler HandlerFunc, middlewares ...MiddlewareFunc) {
	handler = applyMiddlewares(handler, middlewares...)

	key := method + " " + path
	s.tree[key] = handler
}

func (s *ServeMux) Handle(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method("", path, h, m...)
}

func (s *ServeMux) GET(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodGet, path, h, m...)
}

func (s *ServeMux) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodHead, path, h, m...)
}

func (s *ServeMux) POST(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodPost, path, h, m...)
}

func (s *ServeMux) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodPut, path, h, m...)
}

func (s *ServeMux) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodPatch, path, h, m...)
}

func (s *ServeMux) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodDelete, path, h, m...)
}

func (s *ServeMux) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodConnect, path, h, m...)
}

func (s *ServeMux) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodOptions, path, h, m...)
}

func (s *ServeMux) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.method(http.MethodTrace, path, h, m...)
}

type routeGroup struct {
	mux         *ServeMux
	prefix      string
	middlewares []MiddlewareFunc
}

func (r *routeGroup) Use(m ...MiddlewareFunc) {
	r.middlewares = append(r.middlewares, m...)
}

func (r *routeGroup) Group(path string, f func(r Router)) {
	g := &routeGroup{
		mux:         r.mux,
		prefix:      r.prefix + path,
		middlewares: slices.Clone(r.middlewares),
	}
	f(g)
}

func (r *routeGroup) method(method, path string, h HandlerFunc, m ...MiddlewareFunc) {
	p := r.prefix + path
	r.mux.method(method, p, h, slices.Concat(r.middlewares, m)...)
}

func (r *routeGroup) Handle(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method("", path, h, m...)
}

func (r *routeGroup) GET(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodGet, path, h, m...)
}

func (r *routeGroup) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodHead, path, h, m...)
}

func (r *routeGroup) POST(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodPost, path, h, m...)
}

func (r *routeGroup) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodPut, path, h, m...)
}

func (r *routeGroup) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodPatch, path, h, m...)
}

func (r *routeGroup) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodDelete, path, h, m...)
}

func (r *routeGroup) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodConnect, path, h, m...)
}

func (r *routeGroup) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodOptions, path, h, m...)
}

func (r *routeGroup) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.method(http.MethodTrace, path, h, m...)
}
