package tasks

import (
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

type (
	CompleteTaskRequest struct {
		ID     int64 `params:"id" validate:"required,min=1"`
		UserID int64 `json:"-"`
	}
)

func (r CompleteTaskRequest) ToUcModel() ucModel.TaskCompleteRequest {
	return ucModel.TaskCompleteRequest{
		ID:     r.ID,
		UserID: r.UserID,
	}
}
