package config

import (
	"log/slog"
	"os"
)

type Config struct {
	Address string
}

func (cfg *Config) InitLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func Load() Config {
	return Config{
		Address: ":8080",
	}
}
