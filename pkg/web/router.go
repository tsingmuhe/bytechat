package web

var _ Router = &ServeMux{}

type Router interface {
	Use(m ...MiddlewareFunc)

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
