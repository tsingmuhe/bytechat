package handlers

import (
	"log/slog"

	"github.com/tsingmuhe/bytechat/pkg/web"
)

type Handler struct {
	logger *slog.Logger
}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) HelloWorld(request *web.Request) *web.Response {
	return nil
}
