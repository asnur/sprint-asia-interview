package subtasks

import (
	"context"
	"errors"
	obModel "todo-list-be/internal/outbound/model"
	ucModel "todo-list-be/internal/usecase/model/subtasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) UpdateSubTask(ctx context.Context, req ucModel.SubTaskUpdateRequest) (ucModel.SubTaskUpdateResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.SubTaskUpdateResponse{}
	)

	tx := orm.Begin()
	if err := tx.Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] UpdateSubTask: failed to begin transaction: %v", err)
		return ucModel.SubTaskUpdateResponse{}, err
	}

	// Get Detail SubTask
	subtask, err := u.outbound.Repository.SubTasks.GetSubTasks(ctx, tx, obModel.SubTasks{ID: req.ID})
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] UpdateSubTask: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.SubTaskUpdateResponse{}, pkgErr.ErrSubTaskNotFound
		}

		return ucModel.SubTaskUpdateResponse{}, err
	}

	// Get parent task for cache invalidation
	parentTask, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, obModel.Tasks{ID: subtask.TaskID})
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] UpdateSubTask: failed to get parent task: %v", err)
		tx.Rollback()
		return ucModel.SubTaskUpdateResponse{}, err
	}

	// Validate ownership via parent task
	if parentTask.UserID != req.UserID {
		u.resource.Logger.Warnf("[SubTasksUseCase] UpdateSubTask: unauthorized access attempt - user %d trying to update subtask %d of task owned by user %d", req.UserID, subtask.ID, parentTask.UserID)
		tx.Rollback()
		return ucModel.SubTaskUpdateResponse{}, pkgErr.ErrSubTaskNotFound
	}

	// Update only fields that are provided (not empty/zero value)
	if req.Title != "" {
		subtask.Title = req.Title
	}

	if req.DueDate != nil {
		subtask.DueDate = *req.DueDate
	}

	if req.Position != 0 {
		subtask.Position = req.Position
	}

	// Update subtask in repository
	updatedSubTask, err := u.outbound.Repository.SubTasks.UpdateSubTasks(ctx, tx, subtask)
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] UpdateSubTask: %v", err)
		tx.Rollback()
		return ucModel.SubTaskUpdateResponse{}, err
	}

	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] UpdateSubTask: failed to commit transaction: %v", err)
		return ucModel.SubTaskUpdateResponse{}, err
	}

	// Invalidate caches after update
	if err := u.outbound.Cache.SubtaskCache.InvalidateSubtask(ctx, updatedSubTask.TaskID, updatedSubTask.ID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] UpdateSubTask: failed to invalidate subtask cache: %v", err)
	}
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, parentTask.UserID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] UpdateSubTask: failed to invalidate task cache: %v", err)
	}

	// prepare response
	response.ID = updatedSubTask.ID

	return response, nil
}

type IUpdateSubTask interface {
	UpdateSubTask(ctx context.Context, req ucModel.SubTaskUpdateRequest) (ucModel.SubTaskUpdateResponse, error)
}
