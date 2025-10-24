package tasks

import (
	"context"
	"errors"
	"time"
	ucModel "todo-list-be/internal/usecase/model/tasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) GetTask(ctx context.Context, req ucModel.TaskGetRequest) (ucModel.TaskGetResponse, error) {
	var (
		orm         = u.resource.Postgres.DB
		response    = ucModel.TaskGetResponse{}
		overdueTask = false
		subtasks    = make([]ucModel.TaskGetSubTasksResponse, 0)
	)

	// Try to get from cache first
	cachedTask, err := u.outbound.Cache.TaskCache.GetTask(ctx, req.UserID, req.ID)
	if err == nil {
		// Cache hit - transform from cached data
		u.resource.Logger.Info("[TasksUseCase] GetTask: cache hit")

		if !cachedTask.Deadline.IsZero() {
			overdueTask = cachedTask.Deadline.Before(time.Now())
		}

		for _, subTask := range cachedTask.SubTasks {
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

		response = ucModel.TaskGetResponse{
			ID:          cachedTask.ID,
			Title:       cachedTask.Title,
			Description: cachedTask.Description,
			Deadline:    cachedTask.Deadline,
			Priority:    cachedTask.Priority,
			Status:      cachedTask.Status,
			Overdue:     overdueTask,
			SubTasks:    subtasks,
		}

		return response, nil
	}

	// Cache miss - get from database
	u.resource.Logger.Info("[TasksUseCase] GetTask: cache miss, querying database")
	task, err := u.outbound.Repository.Tasks.GetTask(ctx, orm, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] GetTask: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.TaskGetResponse{}, pkgErr.ErrTaskNotFound
		}

		return ucModel.TaskGetResponse{}, err
	}

	// Validate ownership
	if task.UserID != req.UserID {
		u.resource.Logger.Warnf("[TasksUseCase] GetTask: unauthorized access attempt - user %d trying to access task %d owned by user %d", req.UserID, task.ID, task.UserID)
		return ucModel.TaskGetResponse{}, pkgErr.ErrTaskNotFound
	}

	// Store in cache for next time
	if err := u.outbound.Cache.TaskCache.SetTask(ctx, &task); err != nil {
		u.resource.Logger.Warnf("[TasksUseCase] GetTask: failed to cache task: %v", err)
	}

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
	response = ucModel.TaskGetResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Deadline:    task.Deadline,
		Priority:    task.Priority,
		Status:      task.Status,
		Overdue:     overdueTask,
		SubTasks:    subtasks,
	}

	return response, nil
}

type IGetTask interface {
	GetTask(ctx context.Context, req ucModel.TaskGetRequest) (ucModel.TaskGetResponse, error)
}
