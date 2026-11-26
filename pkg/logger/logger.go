package logger

import (
	"log/slog"
	"os"
)

const DefaultAppName = "rtc-log-analyzer"

// Init configures the global structured logger using log/slog.
func Init(env string) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}

	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		opts.Level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}

// ForLayer returns a scoped logger tagged with app, module, and layer metadata.
func ForLayer(app, module, layer string) *slog.Logger {
	if app == "" {
		app = DefaultAppName
	}
	return slog.Default().With(
		"app", app,
		"module", module,
		"layer", layer,
	)
}
