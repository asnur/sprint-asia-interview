package tasks

import (
	"context"
	"errors"
	ucModel "todo-list-be/internal/usecase/model/tasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) DeleteTask(ctx context.Context, req ucModel.TaskDeleteRequest) (ucModel.TaskDeleteResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.TaskDeleteResponse{}
	)

	tx := orm.Begin()
	if err := tx.Error; err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] DeleteTask: failed to begin transaction: %v", err)
		return ucModel.TaskDeleteResponse{}, err
	}

	// Check if task exists
	task, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, ucModel.TaskGetRequest{ID: req.ID}.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] DeleteTask: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.TaskDeleteResponse{}, pkgErr.ErrTaskNotFound
		}

		return ucModel.TaskDeleteResponse{}, err
	}

	// Validate ownership
	if task.UserID != req.UserID {
		u.resource.Logger.Warnf("[TasksUseCase] DeleteTask: unauthorized access attempt - user %d trying to delete task %d owned by user %d", req.UserID, task.ID, task.UserID)
		tx.Rollback()
		return ucModel.TaskDeleteResponse{}, pkgErr.ErrTaskNotFound
	}

	// Delete task in repository
	err = u.outbound.Repository.Tasks.DeleteTask(ctx, tx, req.ID)
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] DeleteTask: %v", err)
		tx.Rollback()
		return ucModel.TaskDeleteResponse{}, err
	}

	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] DeleteTask: failed to commit transaction: %v", err)
		return ucModel.TaskDeleteResponse{}, err
	}

	// Invalidate cache after delete
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, task.UserID); err != nil {
		u.resource.Logger.Warnf("[TasksUseCase] DeleteTask: failed to invalidate cache: %v", err)
	}

	response.ID = req.ID

	return response, nil
}

type IDeleteTask interface {
	DeleteTask(ctx context.Context, req ucModel.TaskDeleteRequest) (ucModel.TaskDeleteResponse, error)
}
