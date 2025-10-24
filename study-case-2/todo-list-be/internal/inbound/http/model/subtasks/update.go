package subtasks

import (
	"time"
	ucModel "todo-list-be/internal/usecase/model/subtasks"
)

type (
	UpdateSubTaskRequest struct {
		ID       int64      `params:"id" validate:"required,min=1"`
		UserID   int64      `json:"-"`
		Title    string     `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
		DueDate  *time.Time `json:"due_date,omitempty"`
		Position int16      `json:"position,omitempty" validate:"omitempty,min=0"`
	}
)

func (r UpdateSubTaskRequest) ToUcModel() ucModel.SubTaskUpdateRequest {
	return ucModel.SubTaskUpdateRequest{
		ID:       r.ID,
		UserID:   r.UserID,
		Title:    r.Title,
		DueDate:  r.DueDate,
		Position: r.Position,
	}
}
