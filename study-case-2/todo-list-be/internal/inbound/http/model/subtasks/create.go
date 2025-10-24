package subtasks

import (
	"time"
	ucModel "todo-list-be/internal/usecase/model/subtasks"
)

type (
	CreateSubTaskRequest struct {
		TaskID      int64     `json:"task_id" validate:"required,min=1"`
		Title       string    `json:"title" validate:"required,min=1,max=255"`
		IsCompleted bool      `json:"is_completed"`
		DueDate     time.Time `json:"due_date" validate:"required"`
		Position    int16     `json:"position" validate:"min=0"`
	}
)

func (r CreateSubTaskRequest) ToUcModel() ucModel.SubTaskCreateRequest {
	return ucModel.SubTaskCreateRequest{
		TaskID:      r.TaskID,
		Title:       r.Title,
		IsCompleted: r.IsCompleted,
		DueDate:     r.DueDate,
		Position:    r.Position,
	}
}
