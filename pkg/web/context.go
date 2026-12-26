package web

import (
	"context"
	"sync"
)

type Context interface {
	context.Context
	Get(key string) (any, bool)
	Set(key string, val any)
}

type valueCtx struct {
	context.Context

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

func newContext() *valueCtx {
	return &valueCtx{Context: context.Background()}
}
