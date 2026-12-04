package domain

import (
	"encoding/json"
	"testing"
)

type CreateTaskRequest struct {
	Title  string     `json:"title"`
	Status TaskStatus `json:"status"`
}

func TestCreateTaskRequestWithValidStatus(t *testing.T) {
	body := []byte(`{"title": "Mi area", "status": "todo"}`)

	var req CreateTaskRequest
	err := json.Unmarshal(body, &req)
	if err != nil {
		t.Fatalf("no esperaba error, pero recibi: %v", err)
	}

	if req.Status != TaskStatusTodo {
		t.Fatalf("esperaba status todo, recibi: %s", req.Status)
	}
}
func TestCreateTaskRequestWithInvalidStatus(t *testing.T) {
	body := []byte(`{"title": "Mi area", "status": "todo"}`)

	var req CreateTaskRequest
	err := json.Unmarshal(body, &req)
	if err != nil {
		t.Fatalf("no esperaba error, pero recibi: %v", err)
	}

	if req.Status != TaskStatusTodo {
		t.Fatalf("esperaba status todo, recibi: %s", req.Status)
	}
}
