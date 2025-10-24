package subtasks

import (
	ucModel "todo-list-be/internal/usecase/model/subtasks"
)

type (
	CompleteSubTaskRequest struct {
		ID     int64 `params:"id" validate:"required,min=1"`
		UserID int64 `json:"-"`
	}
)

func (r CompleteSubTaskRequest) ToUcModel() ucModel.SubTaskCompleteRequest {
	return ucModel.SubTaskCompleteRequest{
		ID:     r.ID,
		UserID: r.UserID,
	}
}
