// Package logger configura el registro estructurado de la aplicación.
package logger

import (
	"io"
	"log/slog"
	"os"
)

// Config define el nivel, el formato y el destino de los logs.
type Config struct {
	Level  slog.Level
	JSON   bool
	Output io.Writer
}

// DefaultConfig devuelve la configuración de logs para desarrollo.
func DefaultConfig() Config {
	return Config{
		Level:  slog.LevelDebug,
		JSON:   false,
		Output: os.Stdout,
	}
}

// ProductionConfig devuelve la configuración de logs en JSON para producción.
func ProductionConfig() Config {
	return Config{
		Level:  slog.LevelInfo,
		JSON:   true,
		Output: os.Stdout,
	}
}

// New crea un logger con la configuración indicada.
func New(config Config) *slog.Logger {
	out := config.Output

	if out == nil {
		out = os.Stdout
	}
	opts := &slog.HandlerOptions{
		Level:     config.Level,
		AddSource: config.Level == slog.LevelDebug,
	}

	var handler slog.Handler
	if config.JSON {
		handler = slog.NewJSONHandler(out, opts)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}
	return slog.New(handler)
}
