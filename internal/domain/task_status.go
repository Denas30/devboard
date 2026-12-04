// Package domain define los tipos y las reglas de negocio de DevBoard.
package domain

import (
	"encoding/json"
	"fmt"
)

// TaskStatus representa el estado de una tarea.
type TaskStatus string

// Estados permitidos para una tarea.
const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
)

// IsValid indica si el estado pertenece al conjunto permitido.
func (status TaskStatus) IsValid() bool {
	switch status {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

// UnmarshalJSON decodifica y valida el estado de la tarea.
func (status *TaskStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	statusTask := TaskStatus(raw)
	if !statusTask.IsValid() {
		return fmt.Errorf("estado de tarea invalido: %q", raw)
	}

	*status = statusTask
	return nil
}
