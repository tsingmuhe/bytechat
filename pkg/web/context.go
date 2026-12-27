package web

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
)

var _ Context = &valueCtx{}

type Context interface {
	context.Context
	Get(key string) (any, bool)
	Set(key string, val any)
	Logger() *slog.Logger
}

type valueCtx struct {
	context.Context
	mux *ServeMux

	lock  sync.RWMutex
	store map[string]any

	logger *slog.Logger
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

func (c *valueCtx) Logger() *slog.Logger {
	return c.logger
}

func newContext(mux *ServeMux, r *http.Request) *valueCtx {
	return &valueCtx{
		Context: r.Context(),
		mux:     mux,
		logger:  mux.logger,
	}
}
