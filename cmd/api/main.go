// Package main
package main

import (
	"os"

	"github.com/Denas30/devboard/internal/domain/handler"
	"github.com/Denas30/devboard/internal/domain/logger"
	"github.com/Denas30/devboard/internal/domain/middlewares"
	"github.com/Denas30/devboard/internal/server"
)

func main() {

	// logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	// 	Level: slog.LevelInfo,
	// }))

	logger := logger.New(logger.DefaultConfig())
	// Aqui arranca el servidor
	srv := server.New(":8080", logger)

	srv.Use(middlewares.Recovery(logger))
	srv.Use(middlewares.Logger(logger))
	healthHander := handler.NewHealthHandler()

	srv.RegisterRoutes("GET /health", healthHander)

	// Ruta temporal para probar Recovery
	// srv.RegisterRoutes("GET /panic", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	panic("error provocado para probar el Recovery")
	// }))

	if err := srv.Start(); err != nil {
		logger.Error("error fatal", "error", err)
		os.Exit(1)
	}
}
