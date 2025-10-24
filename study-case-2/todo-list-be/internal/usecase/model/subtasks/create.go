package subtasks

import (
	"time"
	obModel "todo-list-be/internal/outbound/model"
)

type (
	SubTaskCreateRequest struct {
		TaskID      int64     `json:"task_id"`
		Title       string    `json:"title"`
		IsCompleted bool      `json:"is_completed"`
		DueDate     time.Time `json:"due_date"`
		Position    int16     `json:"position"`
	}

	SubTaskCreateResponse struct {
		ID int64 `json:"id"`
	}
)

func (u SubTaskCreateRequest) ToObModel() obModel.SubTasks {
	return obModel.SubTasks{
		TaskID:      u.TaskID,
		Title:       u.Title,
		IsCompleted: u.IsCompleted,
		DueDate:     u.DueDate,
		Position:    u.Position,
	}
}

func (u SubTaskCreateRequest) ToTaskObModel() obModel.Tasks {
	return obModel.Tasks{
		ID: u.TaskID,
	}
}
