package handlers

import (
	"fmt"
	"net/http"

	"github.com/tsingmuhe/bytechat/pkg/web"
)

func HelloWorld(ctx web.Context, r *http.Request, w http.ResponseWriter) {
	fmt.Fprintf(w, "hello world\n")
}
