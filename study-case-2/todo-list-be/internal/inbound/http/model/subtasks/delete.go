package subtasks

import (
	ucModel "todo-list-be/internal/usecase/model/subtasks"
)

type (
	DeleteSubTaskRequest struct {
		ID     int64 `params:"id" validate:"required,min=1"`
		UserID int64 `json:"-"`
	}
)

func (r DeleteSubTaskRequest) ToUcModel() ucModel.SubTaskDeleteRequest {
	return ucModel.SubTaskDeleteRequest{
		ID:     r.ID,
		UserID: r.UserID,
	}
}
