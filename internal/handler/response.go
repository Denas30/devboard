package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Denas30/devboard/internal/domain"
	"github.com/Denas30/devboard/internal/validator"
)

// errorResponse struct
type errorResponse struct {
	Error   string                      `json:"error"`
	Details []validator.ValidationError `json:"details,omitempty"`
}

// ProblemDetails describe un error devuelto en formato application/problem+json.
type ProblemDetails struct {
	Type     string                      `json:"type"`
	Tittle   string                      `json:"title"`
	Status   int                         `json:"status"`
	Detail   string                      `json:"detail"`
	Instance string                      `json:"instance"`
	Errors   []validator.ValidationError `json:"errors,omitempty"`
}

const problemBaseURL = "https://danielnavarro.dev/errors"

// RespondError que contiene un switch para pasar varios errors
func RespondError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, err error) {
	var problem ProblemDetails
	problem.Instance = request.URL.Path

	switch {
	case errors.Is(err, domain.ErrNotFound):
		problem.Type = problemBaseURL + "/not-found"
		problem.Tittle = "Recurso no encontrado"
		problem.Status = http.StatusNotFound
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrAlreadyExists):
		problem.Type = problemBaseURL + "/conflict"
		problem.Tittle = "Recurso ya existe"
		problem.Status = http.StatusConflict
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		problem.Type = problemBaseURL + "/unauthorized"
		problem.Tittle = "Recurso no autorizado"
		problem.Status = http.StatusUnauthorized
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrForgidden):
		problem.Type = problemBaseURL + "/forgidden"
		problem.Tittle = "Recurso no accesible"
		problem.Status = http.StatusForbidden
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		problem.Type = problemBaseURL + "/invalidinput"
		problem.Tittle = "Recurso no invalido"
		problem.Status = http.StatusBadRequest
		problem.Detail = err.Error()

	default:
		problem.Type = problemBaseURL + "/internal"
		problem.Tittle = "Error interno del servidor"
		problem.Status = http.StatusInternalServerError
		problem.Detail = "error interno del servidor"
		logger.ErrorContext(request.Context(), "Error no clasificado",
			slog.Any("error", err),
			slog.String("path", problem.Instance))
	}
	writer.Header().Set("Content-Type", "application/problem+json")
	writer.WriteHeader(problem.Status)
	if encodeErr := json.NewEncoder(writer).Encode(problem); encodeErr != nil {
		logger.Error("error al escribir problem details", slog.String("error", encodeErr.Error()))
	}
}

// RespondValidationError responde errores de validation
func RespondValidationError(writer http.ResponseWriter, errs []validator.ValidationError) {
	ResponseJSON(writer, http.StatusBadRequest, errorResponse{
		Error:   "datos de entrada inválidos",
		Details: errs,
	})
}

// ResponseJSON envia una respuesta exitosa en formato JSON
func ResponseJSON(writer http.ResponseWriter, status int, data any) {
	respondJSON(writer, status, data)
}

func respondJSON(writer http.ResponseWriter, status int, data any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(data); err != nil {
		slog.Error("error al escribir la respuesta JSON", slog.Any("error", err))
	}
}
