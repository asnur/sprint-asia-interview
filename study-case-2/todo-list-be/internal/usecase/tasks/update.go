package tasks

import (
	"context"
	"errors"
	obModel "todo-list-be/internal/outbound/model"
	ucModel "todo-list-be/internal/usecase/model/tasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) UpdateTask(ctx context.Context, req ucModel.TaskUpdateRequest) (ucModel.TaskUpdateResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.TaskUpdateResponse{}
	)

	tx := orm.Begin()
	if err := tx.Error; err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] UpdateTask: failed to begin transaction: %v", err)
		return ucModel.TaskUpdateResponse{}, err
	}

	// Get Detail Task
	task, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, obModel.Tasks{ID: req.ID})
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] UpdateTask: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.TaskUpdateResponse{}, pkgErr.ErrTaskNotFound
		}

		return ucModel.TaskUpdateResponse{}, err
	}

	// Validate ownership
	if task.UserID != req.UserID {
		u.resource.Logger.Warnf("[TasksUseCase] UpdateTask: unauthorized access attempt - user %d trying to update task %d owned by user %d", req.UserID, task.ID, task.UserID)
		tx.Rollback()
		return ucModel.TaskUpdateResponse{}, pkgErr.ErrTaskNotFound
	}

	// Update only fields that are provided (not empty/zero value)
	if req.Title != "" {
		task.Title = req.Title
	}

	if req.Description != "" {
		task.Description = req.Description
	}

	if req.Deadline != nil {
		task.Deadline = *req.Deadline
	}

	if req.Priority != 0 {
		task.Priority = req.Priority
	}

	if req.Status != "" {
		task.Status = req.Status
	}

	// Update task in repository
	updatedTask, err := u.outbound.Repository.Tasks.UpdateTask(ctx, tx, task)
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] UpdateTask: %v", err)
		tx.Rollback()
		return ucModel.TaskUpdateResponse{}, err
	}

	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] UpdateTask: failed to commit transaction: %v", err)
		return ucModel.TaskUpdateResponse{}, err
	}

	// Invalidate cache after update
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, updatedTask.UserID); err != nil {
		u.resource.Logger.Warnf("[TasksUseCase] UpdateTask: failed to invalidate cache: %v", err)
	}

	// prepare response
	response.ID = updatedTask.ID

	return response, nil
}

type IUpdateTask interface {
	UpdateTask(ctx context.Context, req ucModel.TaskUpdateRequest) (ucModel.TaskUpdateResponse, error)
}
