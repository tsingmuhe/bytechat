package web

import "context"

type Context interface {
	context.Context

	Name() string
}

type valueCtx struct {
	name string
	context.Context
}

func (v *valueCtx) Name() string {
	return v.name
}

func newContext() *valueCtx {
	return &valueCtx{Context: context.Background(), name: "sunchp"}
}
