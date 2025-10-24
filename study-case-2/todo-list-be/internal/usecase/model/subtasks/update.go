package subtasks

import (
	"time"
	obModel "todo-list-be/internal/outbound/model"
)

type (
	SubTaskUpdateRequest struct {
		ID       int64      `json:"id"`
		UserID   int64      `json:"user_id"`
		Title    string     `json:"title,omitempty"`
		DueDate  *time.Time `json:"due_date,omitempty"`
		Position int16      `json:"position,omitempty"`
	}

	SubTaskUpdateResponse struct {
		ID int64 `json:"id"`
	}
)

func (u SubTaskUpdateRequest) ToObModel() obModel.SubTasks {
	result := obModel.SubTasks{
		ID:       u.ID,
		Title:    u.Title,
		Position: u.Position,
	}

	if u.DueDate != nil {
		result.DueDate = *u.DueDate
	}

	return result
}
