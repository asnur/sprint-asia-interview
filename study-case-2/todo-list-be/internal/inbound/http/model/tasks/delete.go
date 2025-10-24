package tasks

import (
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

type (
	DeleteTaskRequest struct {
		ID     int64 `params:"id" validate:"required,min=1"`
		UserID int64 `json:"-"`
	}
)

func (r DeleteTaskRequest) ToUcModel() ucModel.TaskDeleteRequest {
	return ucModel.TaskDeleteRequest{
		ID:     r.ID,
		UserID: r.UserID,
	}
}
