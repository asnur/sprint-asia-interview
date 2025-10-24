package tasks

import (
	"time"
	obModel "todo-list-be/internal/outbound/model"
)

type (
	TaskGetRequest struct {
		UserID int64 `json:"user_id"`
		ID     int64 `json:"id"`
	}

	TaskGetResponse struct {
		ID          int64                     `json:"id"`
		Title       string                    `json:"title"`
		Description string                    `json:"description"`
		Priority    int16                     `json:"priority"`
		Deadline    time.Time                 `json:"deadline"`
		Status      string                    `json:"status"`
		CompletedAt *string                   `json:"completed_at,omitempty"`
		Overdue     bool                      `json:"overdue"`
		SubTasks    []TaskGetSubTasksResponse `json:"sub_tasks"`
	}

	TaskGetSubTasksResponse struct {
		ID          int64      `json:"id"`
		Title       string     `json:"title"`
		IsCompleted bool       `json:"is_completed"`
		DueDate     time.Time  `json:"due_date"`
		Position    int16      `json:"position"`
		CompletedAt *time.Time `json:"completed_at,omitempty"`
		Overdue     bool       `json:"overdue"`
	}
)

func (u TaskGetRequest) ToObModel() obModel.Tasks {
	return obModel.Tasks{
		UserID: u.UserID,
		ID:     u.ID,
	}
}
