package handlers

import (
	"log/slog"
	"net/http"
)

func HelloWorld(r *http.Request, w http.ResponseWriter) {
	slog.Info("hello world")
}
