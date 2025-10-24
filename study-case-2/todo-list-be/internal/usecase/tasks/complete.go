package tasks

import (
	"context"
	"errors"
	"fmt"
	"time"
	ucModel "todo-list-be/internal/usecase/model/tasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) CompleteTask(ctx context.Context, req ucModel.TaskCompleteRequest) (ucModel.TaskCompleteResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.TaskCompleteResponse{ID: req.ID}
	)

	tx := orm.Begin()
	if err := tx.Error; err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] CompleteTask: failed to begin transaction: %v", err)
		return ucModel.TaskCompleteResponse{}, err
	}

	// Get Detail Task to check existence
	task, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] CompleteTask: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.TaskCompleteResponse{}, pkgErr.ErrTaskNotFound
		}

		return ucModel.TaskCompleteResponse{}, err
	}

	// Validate ownership
	if task.UserID != req.UserID {
		u.resource.Logger.Warnf("[TasksUseCase] CompleteTask: unauthorized access attempt - user %d trying to complete task %d owned by user %d", req.UserID, task.ID, task.UserID)
		tx.Rollback()
		return ucModel.TaskCompleteResponse{}, pkgErr.ErrTaskNotFound
	}

	// Check if all subtasks are completed
	if len(task.SubTasks) > 0 {
		for _, subTask := range task.SubTasks {
			if !subTask.IsCompleted {
				tx.Rollback()
				return ucModel.TaskCompleteResponse{}, fmt.Errorf("cannot complete task before all subtasks are completed")
			}
		}
	}

	// Check if task already completed
	if task.CompletedAt != nil {
		tx.Rollback()
		return ucModel.TaskCompleteResponse{}, fmt.Errorf("task already completed")
	}

	t := time.Now()
	task.CompletedAt = &t
	task.Status = "completed"

	// Complete task in repository
	_, err = u.outbound.Repository.Tasks.UpdateTask(ctx, tx, task)
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] CompleteTask: %v", err)
		return ucModel.TaskCompleteResponse{}, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] CompleteTask: failed to commit transaction: %v", err)
		return ucModel.TaskCompleteResponse{}, err
	}

	// Invalidate cache after complete
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, task.UserID); err != nil {
		u.resource.Logger.Warnf("[TasksUseCase] CompleteTask: failed to invalidate cache: %v", err)
	}

	return response, nil
}

type ICompleteTask interface {
	CompleteTask(ctx context.Context, req ucModel.TaskCompleteRequest) (ucModel.TaskCompleteResponse, error)
}
