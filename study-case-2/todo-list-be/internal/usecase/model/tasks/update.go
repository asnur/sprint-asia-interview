package tasks

import (
	"time"
	obModel "todo-list-be/internal/outbound/model"
)

type (
	TaskUpdateRequest struct {
		ID          int64      `json:"id"`
		UserID      int64      `json:"user_id"`
		Title       string     `json:"title,omitempty"`
		Description string     `json:"description,omitempty"`
		Deadline    *time.Time `json:"deadline,omitempty"`
		Priority    int16      `json:"priority,omitempty"`
		Status      string     `json:"status,omitempty"`
	}

	TaskUpdateResponse struct {
		ID int64 `json:"id"`
	}
)

func (u TaskUpdateRequest) ToObModel() obModel.Tasks {
	return obModel.Tasks{
		ID:          u.ID,
		Title:       u.Title,
		Description: u.Description,
		Deadline:    *u.Deadline,
		Priority:    u.Priority,
		Status:      u.Status,
	}
}
