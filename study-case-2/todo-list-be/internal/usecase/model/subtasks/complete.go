package subtasks

import (
	obModel "todo-list-be/internal/outbound/model"
)

type (
	SubTaskCompleteRequest struct {
		ID     int64 `json:"id"`
		UserID int64 `json:"user_id"`
	}

	SubTaskCompleteResponse struct {
		ID int64 `json:"id"`
	}
)

func (u SubTaskCompleteRequest) ToObModel() obModel.SubTasks {
	return obModel.SubTasks{
		ID: u.ID,
	}
}
