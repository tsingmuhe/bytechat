package config

import (
	"log/slog"
	"os"
)

type Config struct {
	Address string

	Database Database
}

type Database struct {
	DSN string
}

func (cfg *Config) InitLogger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	return logger
}

func Load() Config {
	return Config{
		Address: ":8080",
		Database: Database{
			DSN: "postgresql://postgres:admin@localhost:5432/appdb",
		},
	}
}
