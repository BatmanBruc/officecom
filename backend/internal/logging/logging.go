package logging

import (
	"log/slog"
	"os"

	"officecom/backend/internal/config"
)

// New создаёт логгер: текстовый в development, JSON в остальных окружениях.
func New(cfg *config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}

	var handler slog.Handler
	if cfg.Env == "development" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return slog.New(handler).With("service", "officecom-api", "env", cfg.Env)
}
