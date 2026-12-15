package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Denas30/devboard/internal/domain"
	"github.com/Denas30/devboard/internal/usecase"
	"github.com/Denas30/devboard/internal/validator"
)

// TaskHandler struct
type TaskHandler struct {
	usercase  *usecase.TaskUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

// NewTaskHandler crea el manejador HTTP de tareas.
func NewTaskHandler(uc *usecase.TaskUseCase, v *validator.Validator, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{
		usercase:  uc,
		validator: v,
		logger:    logger,
	}
}

// createTaskRequest estructura
type createTaskRequest struct {
	ProjectID string `json:"project_id" validate:"required"`
	Title     string `json:"title" validate:"required,min=3,max=200"`
}

// createTaskResponse estructira
type createTaskResponse struct {
	ProjectID string `json:"project_id"`
	Title     string `json:"title"`
}

// Create valida la solicitud y crea una tarea.
//
// @Summary	Crear tarea
// @Description Registra una nueva tarea en el sistema
// @Tags  tasks
// @Accept json
// @Produce json
// @Param request body	createTaskRequest	true "Datos de la tarea"
// @Success 201 {object} createTaskResponse
// @Failure 400 {object} ProblemDetails
// @Router /tasks [post]
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		RespondValidationError(w, errs)
		return
	}

	task, err := h.usercase.CreateTask(r.Context(), req.ProjectID, req.Title, "system")
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	ResponseJSON(w, http.StatusCreated, createTaskResponse{
		ProjectID: task.ProjectID,
		Title:     task.Title,
	})
}
