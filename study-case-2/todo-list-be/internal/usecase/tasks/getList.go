package tasks

import (
	"context"
	"errors"
	"time"

	ucModel "todo-list-be/internal/usecase/model/tasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) GetListTask(ctx context.Context, req ucModel.TaskGetListRequest) (ucModel.TaskGetListResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.TaskGetListResponse{
			Tasks: make([]ucModel.TaskGetResponse, 0),
		}
	)

	// Try to get from cache first
	cachedTasks, err := u.outbound.Cache.TaskCache.GetListTask(ctx, req.UserID, req.Status)
	if err == nil {
		// Cache hit
		u.resource.Logger.Info("[TasksUseCase] GetListTask: cache hit")

		for _, task := range cachedTasks {
			overdueTask := false
			subtasks := make([]ucModel.TaskGetSubTasksResponse, 0)

			if !task.Deadline.IsZero() {
				overdueTask = task.Deadline.Before(time.Now())
			}

			for _, subTask := range task.SubTasks {
				overDueSubTask := false
				if !subTask.DueDate.IsZero() {
					overDueSubTask = subTask.DueDate.Before(time.Now())
				}

				subtasks = append(subtasks, ucModel.TaskGetSubTasksResponse{
					ID:          subTask.ID,
					Title:       subTask.Title,
					IsCompleted: subTask.IsCompleted,
					DueDate:     subTask.DueDate,
					Position:    subTask.Position,
					CompletedAt: subTask.CompletedAt,
					Overdue:     overDueSubTask,
				})
			}

			response.Tasks = append(response.Tasks, ucModel.TaskGetResponse{
				ID:          task.ID,
				Title:       task.Title,
				Description: task.Description,
				Deadline:    task.Deadline,
				Priority:    task.Priority,
				Status:      task.Status,
				Overdue:     overdueTask,
				SubTasks:    subtasks,
			})
		}

		return response, nil
	}

	// Cache miss - get from database
	u.resource.Logger.Info("[TasksUseCase] GetListTask: cache miss, querying database")
	tasks, err := u.outbound.Repository.Tasks.GetListTask(ctx, orm, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] GetListTask: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.TaskGetListResponse{}, pkgErr.ErrTaskNotFound
		}
		return ucModel.TaskGetListResponse{}, err
	}

	// Store in cache for next time
	if err := u.outbound.Cache.TaskCache.SetListTask(ctx, req.UserID, req.Status, tasks); err != nil {
		u.resource.Logger.Warnf("[TasksUseCase] GetListTask: failed to cache tasks: %v", err)
	}

	for _, task := range tasks {
		overdueTask := false
		subtasks := make([]ucModel.TaskGetSubTasksResponse, 0)

		if !task.Deadline.IsZero() {
			overdueTask = task.Deadline.Before(time.Now())
		}

		for _, subTask := range task.SubTasks {
			overDueSubTask := false
			if !subTask.DueDate.IsZero() {
				overDueSubTask = subTask.DueDate.Before(time.Now())
			}

			subtasks = append(subtasks, ucModel.TaskGetSubTasksResponse{
				ID:          subTask.ID,
				Title:       subTask.Title,
				IsCompleted: subTask.IsCompleted,
				DueDate:     subTask.DueDate,
				Position:    subTask.Position,
				CompletedAt: subTask.CompletedAt,
				Overdue:     overDueSubTask,
			})
		}

		// prepare task response
		response.Tasks = append(response.Tasks, ucModel.TaskGetResponse{
			ID:          task.ID,
			Title:       task.Title,
			Description: task.Description,
			Deadline:    task.Deadline,
			Priority:    task.Priority,
			Status:      task.Status,
			Overdue:     overdueTask,
			SubTasks:    subtasks,
		})
	}

	return response, nil
}

type IGetListTask interface {
	GetListTask(ctx context.Context, req ucModel.TaskGetListRequest) (ucModel.TaskGetListResponse, error)
}
