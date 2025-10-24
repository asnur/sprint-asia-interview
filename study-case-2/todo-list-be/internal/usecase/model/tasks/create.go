package tasks

import (
	"time"
	obModel "todo-list-be/internal/outbound/model"
)

type (
	TaskCreateRequest struct {
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Priority    int16     `json:"priority"`
		Deadline    time.Time `json:"deadline"`
		UserID      int64     `json:"user_id"`
	}

	TaskCreateResponse struct {
		ID int64 `json:"id"`
	}
)

func (u TaskCreateRequest) ToObModel() obModel.Tasks {
	return obModel.Tasks{
		Title:       u.Title,
		Description: u.Description,
		Priority:    u.Priority,
		Deadline:    u.Deadline,
		UserID:      u.UserID,
	}
}
