package tasks

import (
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

type (
	GetListTaskRequest struct {
		UserID int64  `json:"-"` // Will be populated from JWT token
		Status string `query:"status" validate:"omitempty,oneof=pending in_progress completed"`
	}
)

func (r GetListTaskRequest) ToUcModel() ucModel.TaskGetListRequest {
	return ucModel.TaskGetListRequest{
		UserID: r.UserID,
		Status: r.Status,
	}
}
