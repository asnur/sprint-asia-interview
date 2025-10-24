package tasks

import (
	obModel "todo-list-be/internal/outbound/model"
)

type (
	TaskCompleteRequest struct {
		ID     int64 `json:"id"`
		UserID int64 `json:"user_id"`
	}

	TaskCompleteResponse struct {
		ID int64 `json:"id"`
	}
)

func (u TaskCompleteRequest) ToObModel() obModel.Tasks {
	return obModel.Tasks{
		ID: u.ID,
	}
}
