// Package handler contiene los manejadores HTTP de la API.
package handler

import (
	"encoding/json"
	"net/http"
)

// HealthHandler responde con el estado y la versión de la API.
type HealthHandler struct{}

// NewHealthHandler crea un manejador para la ruta de salud.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// healthResponse struct private
type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// HealthHandler verifica que el servidor este funcionando
//
// @Summary Health check
// @Description verifica que el servidor esta corriendo y respondiendo
// @Tags system
// @Produce json
// @Success 200 {object} healthResponse
// @Router /health [get]
func (handler *HealthHandler) ServeHTTP(writer http.ResponseWriter, _ *http.Request) {
	resp := healthResponse{
		Status:  "ok",
		Version: "1.0.0",
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK) //opcional

	if err := json.NewEncoder(writer).Encode(resp); err != nil {
		return
	}
}
