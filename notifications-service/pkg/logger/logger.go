package logger

import (
	"log"
	"log/slog"
	"notifications-service/config"
)

func SetupLogger(cfg *config.Config) *slog.Logger {
	logger := slog.New(slog.NewTextHandler(log.Writer(), &slog.HandlerOptions{
		Level: getLogLevel(cfg.App.Stage),
	}))

	return logger
}

func getLogLevel(stage string) slog.Level {
	switch stage {
	case "dev":
		return slog.LevelDebug
	case "prod":
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
