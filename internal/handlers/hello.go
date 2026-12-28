package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/tsingmuhe/bytechat/internal/db"
)

func HelloWorld(r *http.Request, w http.ResponseWriter) {
	user, err := db.GetUser(r.Context(), 1)
	if err != nil {
		slog.Info(err.Error())
		return
	}

	userJson, _ := json.Marshal(user)

	slog.Info(string(userJson))
}
