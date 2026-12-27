package web

import (
	"context"
	"log/slog"
	"sync"
)

type Context interface {
	context.Context
	Get(key string) (any, bool)
	Set(key string, val any)
}

type valueCtx struct {
	lock sync.RWMutex

	mux    *ServeMux
	logger *slog.Logger

	//reset
	context.Context
	store map[string]any
}

func (c *valueCtx) Get(key string) (any, bool) {
	c.lock.RLock()
	v, ok := c.store[key]
	c.lock.RUnlock()
	return v, ok
}

func (c *valueCtx) Set(key string, val any) {
	c.lock.Lock()
	if c.store == nil {
		c.store = make(map[string]any)
	}
	c.store[key] = val
	c.lock.Unlock()
}

func (c *valueCtx) Reset(context context.Context) {
	clear(c.store)
	c.Context = context
}

func newContext(mux *ServeMux) *valueCtx {
	return &valueCtx{
		mux:    mux,
		logger: mux.logger,
	}
}
