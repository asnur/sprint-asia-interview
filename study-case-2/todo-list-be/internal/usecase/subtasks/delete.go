package subtasks

import (
	"context"
	"errors"
	ucModel "todo-list-be/internal/usecase/model/subtasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) DeleteSubTask(ctx context.Context, req ucModel.SubTaskDeleteRequest) (ucModel.SubTaskDeleteResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.SubTaskDeleteResponse{}
	)

	tx := orm.Begin()
	if err := tx.Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] DeleteSubTask: failed to begin transaction: %v", err)
		return ucModel.SubTaskDeleteResponse{}, err
	}

	// Check if subtask exists
	subtask, err := u.outbound.Repository.SubTasks.GetSubTasks(ctx, tx, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] DeleteSubTask: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.SubTaskDeleteResponse{}, pkgErr.ErrSubTaskNotFound
		}

		return ucModel.SubTaskDeleteResponse{}, err
	}

	// Get parent task for cache invalidation
	parentTask, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, ucModel.SubTaskCreateRequest{TaskID: subtask.TaskID}.ToTaskObModel())
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] DeleteSubTask: failed to get parent task: %v", err)
		tx.Rollback()
		return ucModel.SubTaskDeleteResponse{}, err
	}

	// Validate ownership via parent task
	if parentTask.UserID != req.UserID {
		u.resource.Logger.Warnf("[SubTasksUseCase] DeleteSubTask: unauthorized access attempt - user %d trying to delete subtask %d of task owned by user %d", req.UserID, subtask.ID, parentTask.UserID)
		tx.Rollback()
		return ucModel.SubTaskDeleteResponse{}, pkgErr.ErrSubTaskNotFound
	}

	// Delete subtask in repository
	err = u.outbound.Repository.SubTasks.DeleteSubTasks(ctx, tx, req.ID)
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] DeleteSubTask: %v", err)
		tx.Rollback()
		return ucModel.SubTaskDeleteResponse{}, err
	}

	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] DeleteSubTask: failed to commit transaction: %v", err)
		return ucModel.SubTaskDeleteResponse{}, err
	}

	// Invalidate caches after delete
	if err := u.outbound.Cache.SubtaskCache.InvalidateSubtask(ctx, subtask.TaskID, req.ID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] DeleteSubTask: failed to invalidate subtask cache: %v", err)
	}
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, parentTask.UserID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] DeleteSubTask: failed to invalidate task cache: %v", err)
	}

	// prepare response
	response.ID = req.ID

	return response, nil
}

type IDeleteSubTask interface {
	DeleteSubTask(ctx context.Context, req ucModel.SubTaskDeleteRequest) (ucModel.SubTaskDeleteResponse, error)
}
