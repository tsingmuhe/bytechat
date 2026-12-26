package web

import (
	"context"
	"log/slog"
	"os"
	"sync"
)

type Context interface {
	context.Context
	Get(key string) (any, bool)
	Set(key string, val any)
}

type valueCtx struct {
	context.Context

	mux     *ServeMux
	handler HandlerFunc
	logger  *slog.Logger

	lock  sync.RWMutex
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

func (c *valueCtx) Reset() {
	clear(c.store)
	c.handler = nil
}

func newContext(mux *ServeMux) *valueCtx {
	c := &valueCtx{
		Context: context.Background(),
		mux:     mux,
	}

	logger := mux.logger
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	c.logger = logger

	return c
}
