// Package notification define las estrategias de notificación de DevBoard.
package notification

import (
	"context"
	"log/slog"
)

// Notifier es la interfaz que define el contrato de notificación
type Notifier interface {
	Notify(ctx context.Context, userID string, message string) error
}

// LogNotifier registra la notification en los logs
type LogNotifier struct {
	logger *slog.Logger
}

// NewLogNotifier constructor de lognotifier
func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

// Notify es el metodo para enviar notificaciones en los logs
func (notifier *LogNotifier) Notify(ctx context.Context, userID string, message string) error {
	notifier.logger.InfoContext(ctx, "notificación enviada",
		slog.String("user_id", userID),
		slog.String("message", message),
	)
	return nil
}

// NoOpNotifier struct que no notifica pero ayuda a probar
type NoOpNotifier struct{}

// Notify devuelve éxito sin enviar ninguna notificación.
func (notifier *NoOpNotifier) Notify(_ context.Context, _, _ string) error {
	return nil
}
