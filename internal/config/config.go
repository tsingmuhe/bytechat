package config

import (
	"log/slog"
	"os"
)

type Config struct {
	Address string
}

func (cfg *Config) InitLogger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	return logger
}

func Load() Config {
	return Config{
		Address: ":8080",
	}
}
