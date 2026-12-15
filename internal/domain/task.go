package domain

import (
	"errors"
	"time"
)

// Task representa una tarea dentro del tablero
type Task struct {
	ID          string
	ProjectID   string
	Title       string
	Description string
	Status      TaskStatus
	AssigneeID  *string
	CreatedBy   string
	CreatedAt   time.Time
	UpdateAt    time.Time
}

// NewTask contruye una tarea nueva
func NewTask(projectID, title, createdBy string) *Task {
	now := time.Now()

	return &Task{
		ProjectID: projectID,
		Title:     title,
		Status:    TaskStatusTodo,
		CreatedBy: createdBy,
		CreatedAt: now,
		UpdateAt:  now,
	}
}

var (
	//ErrTaskAlreadyDone tarea ya terminada
	ErrTaskAlreadyDone = errors.New("la tarea ya está completada")
	// ErrTaskNotAssignable tarea no asignable en un estado done
	ErrTaskNotAssignable = errors.New("la tarea no puede asignarse en este estado")
)

// AssignTo asigna la tarea al usuario indicado si la tarea sigue abierta.
func (t *Task) AssignTo(userID string) error {
	if t.Status == TaskStatusDone {
		return ErrTaskNotAssignable
	}
	t.AssigneeID = &userID
	t.UpdateAt = time.Now()
	return nil
}

// MarkAsDone marca la tarea como completada
func (t *Task) MarkAsDone(_ string) error {
	if t.Status == TaskStatusDone {
		return ErrTaskAlreadyDone
	}
	t.Status = TaskStatusDone
	t.UpdateAt = time.Now()
	return nil
}

// MoveToStatus mueve la tarea a un nuevo estado del tablero
func (t *Task) MoveToStatus(newStatus TaskStatus) error {
	if !newStatus.IsValid() {
		return errors.New("estado destino inválido")
	}
	t.Status = newStatus
	t.UpdateAt = time.Now()
	return nil
}
