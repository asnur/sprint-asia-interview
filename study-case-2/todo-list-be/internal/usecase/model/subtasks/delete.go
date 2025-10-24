package subtasks

import (
	obModel "todo-list-be/internal/outbound/model"
)

type (
	SubTaskDeleteRequest struct {
		ID     int64 `json:"id"`
		UserID int64 `json:"user_id"`
	}

	SubTaskDeleteResponse struct {
		ID int64 `json:"id"`
	}
)

func (u SubTaskDeleteRequest) ToObModel() obModel.SubTasks {
	return obModel.SubTasks{
		ID: u.ID,
	}
}
