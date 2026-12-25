package main

import (
	"os"

	"github.com/tsingmuhe/bytechat/internal/bootstrap"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		os.Exit(1)
	}
}
