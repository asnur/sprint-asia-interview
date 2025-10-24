package tasks

import (
	"time"
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

type (
	UpdateTaskRequest struct {
		ID          int64      `params:"id" validate:"required,min=1"`
		UserID      int64      `json:"-"`
		Title       string     `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
		Description string     `json:"description,omitempty" validate:"omitempty,max=1000"`
		Deadline    *time.Time `json:"deadline,omitempty"`
		Priority    int16      `json:"priority,omitempty" validate:"omitempty,min=1,max=5"`
		Status      string     `json:"status,omitempty" validate:"omitempty,oneof=pending in_progress completed"`
	}
)

func (r UpdateTaskRequest) ToUcModel() ucModel.TaskUpdateRequest {
	return ucModel.TaskUpdateRequest{
		ID:          r.ID,
		UserID:      r.UserID,
		Title:       r.Title,
		Description: r.Description,
		Deadline:    r.Deadline,
		Priority:    r.Priority,
		Status:      r.Status,
	}
}
