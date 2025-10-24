package tasks

import (
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

type (
	GetTaskRequest struct {
		UserID int64 `json:"-"` // Will be populated from JWT token
		ID     int64 `params:"id" validate:"required,min=1"`
	}
)

func (r GetTaskRequest) ToUcModel() ucModel.TaskGetRequest {
	return ucModel.TaskGetRequest{
		UserID: r.UserID,
		ID:     r.ID,
	}
}
