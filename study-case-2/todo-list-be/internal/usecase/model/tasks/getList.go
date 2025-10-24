package tasks

import (
	obModel "todo-list-be/internal/outbound/model"
)

type (
	TaskGetListRequest struct {
		UserID int64  `json:"user_id"`
		Status string `json:"status"`
	}

	TaskGetListResponse struct {
		Tasks []TaskGetResponse `json:"tasks"`
	}
)

func (u TaskGetListRequest) ToObModel() obModel.Tasks {
	return obModel.Tasks{
		UserID: u.UserID,
		Status: u.Status,
	}
}
