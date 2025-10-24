package tasks

import (
	"time"
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

type (
	CreateTaskRequest struct {
		Title       string    `json:"title" validate:"required,min=1,max=255"`
		Description string    `json:"description" validate:"max=1000"`
		Priority    int16     `json:"priority" validate:"required,min=1,max=5"`
		Deadline    time.Time `json:"deadline" validate:"required"`
		UserID      int64     `json:"-"`
	}
)

func (r CreateTaskRequest) ToUcModel() ucModel.TaskCreateRequest {
	return ucModel.TaskCreateRequest{
		Title:       r.Title,
		Description: r.Description,
		Priority:    r.Priority,
		Deadline:    r.Deadline,
		UserID:      r.UserID,
	}
}
