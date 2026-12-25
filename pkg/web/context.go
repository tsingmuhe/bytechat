package web

import "context"

type Context interface {
	context.Context
}

type valueCtx struct {
}
