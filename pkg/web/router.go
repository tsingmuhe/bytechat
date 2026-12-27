package web

import (
	"log/slog"
	"net/http"
	"os"
	"slices"
	"sync"
)

var _ Router = &ServeMux{}

type Router interface {
	Group(path string, f func(r Router))

	Use(m ...MiddlewareFunc)

	GET(path string, h HandlerFunc, m ...MiddlewareFunc)
	HEAD(path string, h HandlerFunc, m ...MiddlewareFunc)
	POST(path string, h HandlerFunc, m ...MiddlewareFunc)
	PUT(path string, h HandlerFunc, m ...MiddlewareFunc)
	PATCH(path string, h HandlerFunc, m ...MiddlewareFunc)
	DELETE(path string, h HandlerFunc, m ...MiddlewareFunc)
	CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc)
	OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc)
	TRACE(path string, h HandlerFunc, m ...MiddlewareFunc)
	Any(path string, h HandlerFunc, m ...MiddlewareFunc)
}

type ServeMux struct {
	mux *http.ServeMux

	middlewares []MiddlewareFunc
	contextPool sync.Pool

	logger *slog.Logger
}

func NewServeMux(logger *slog.Logger) *ServeMux {
	mux := new(ServeMux)

	mux.mux = http.NewServeMux()

	mux.logger = logger
	if mux.logger == nil {
		mux.logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}

	mux.contextPool.New = func() any {
		return newContext(mux)
	}

	return mux
}

func (s *ServeMux) Use(m ...MiddlewareFunc) {
	s.middlewares = append(s.middlewares, m...)
}

func (s *ServeMux) Group(path string, f func(r Router)) {
	g := &routeGroup{
		mux:    s,
		prefix: path,
	}
	f(g)
}

func (s *ServeMux) GET(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodGet, path, h, m...)
}

func (s *ServeMux) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodHead, path, h, m...)
}

func (s *ServeMux) POST(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodPost, path, h, m...)
}

func (s *ServeMux) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodPut, path, h, m...)
}

func (s *ServeMux) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodPatch, path, h, m...)
}

func (s *ServeMux) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodDelete, path, h, m...)
}

func (s *ServeMux) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodConnect, path, h, m...)
}

func (s *ServeMux) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodOptions, path, h, m...)
}

func (s *ServeMux) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle(http.MethodTrace, path, h, m...)
}

func (s *ServeMux) Any(path string, h HandlerFunc, m ...MiddlewareFunc) {
	s.handle("", path, h, m...)
}

func (s *ServeMux) handle(method, path string, h HandlerFunc, m ...MiddlewareFunc) {
	p := path
	if method != "" {
		p = method + " " + path
	}
	chain := applyMiddlewares(h, slices.Concat(s.middlewares, m)...)

	s.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
		c := s.contextPool.Get().(*valueCtx)
		defer func() {
			s.contextPool.Put(c)
		}()

		c.Reset(r.Context())

		chain(c, r, w)
	})
}

func (s *ServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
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

func (r *routeGroup) Any(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle("", path, h, m...)
}

func (r *routeGroup) GET(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodGet, path, h, m...)
}

func (r *routeGroup) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodHead, path, h, m...)
}

func (r *routeGroup) POST(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodPost, path, h, m...)
}

func (r *routeGroup) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodPut, path, h, m...)
}

func (r *routeGroup) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodPatch, path, h, m...)
}

func (r *routeGroup) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodDelete, path, h, m...)
}

func (r *routeGroup) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodConnect, path, h, m...)
}

func (r *routeGroup) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodOptions, path, h, m...)
}

func (r *routeGroup) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) {
	r.handle(http.MethodTrace, path, h, m...)
}

func (r *routeGroup) handle(method, path string, h HandlerFunc, m ...MiddlewareFunc) {
	p := r.prefix + path
	r.mux.handle(method, p, h, slices.Concat(r.middlewares, m)...)
}
