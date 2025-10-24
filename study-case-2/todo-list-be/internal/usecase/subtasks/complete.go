package subtasks

import (
	"context"
	"errors"
	"time"

	obModel "todo-list-be/internal/outbound/model"
	ucModel "todo-list-be/internal/usecase/model/subtasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) CompleteSubTask(ctx context.Context, req ucModel.SubTaskCompleteRequest) (ucModel.SubTaskCompleteResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.SubTaskCompleteResponse{}
	)

	tx := orm.Begin()
	if tx.Error != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: failed to begin transaction: %v", tx.Error)
		return ucModel.SubTaskCompleteResponse{}, tx.Error
	}

	// Get Detail SubTask
	subTask, err := u.outbound.Repository.SubTasks.GetSubTasks(ctx, tx, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.SubTaskCompleteResponse{}, pkgErr.ErrSubTaskNotFound
		}

		return ucModel.SubTaskCompleteResponse{}, err
	}

	// Get parent task for cache invalidation
	parentTask, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, obModel.Tasks{ID: subTask.TaskID})
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: failed to get parent task: %v", err)
		tx.Rollback()
		return ucModel.SubTaskCompleteResponse{}, err
	}

	// Validate ownership via parent task
	if parentTask.UserID != req.UserID {
		u.resource.Logger.Warnf("[SubTasksUseCase] CompleteSubTask: unauthorized access attempt - user %d trying to complete subtask %d of task owned by user %d", req.UserID, subTask.ID, parentTask.UserID)
		tx.Rollback()
		return ucModel.SubTaskCompleteResponse{}, pkgErr.ErrSubTaskNotFound
	}

	// Check if already completed
	if subTask.IsCompleted {
		tx.Rollback()
		response.ID = subTask.ID
		return response, nil
	}

	// Mark this subtask as completed
	t := time.Now()
	subTask.IsCompleted = true
	subTask.CompletedAt = &t

	// Complete subtask in repository
	completedSubTask, err := u.outbound.Repository.SubTasks.UpdateSubTasks(ctx, tx, subTask)
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: %v", err)
		tx.Rollback()
		return ucModel.SubTaskCompleteResponse{}, err
	}

	// Check if all subtasks of parent task are now completed
	subTasks, err := u.outbound.Repository.SubTasks.GetListSubTasks(ctx, tx, obModel.SubTasks{TaskID: subTask.TaskID})
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: failed to get subtasks list: %v", err)
		tx.Rollback()
		return ucModel.SubTaskCompleteResponse{}, err
	}

	// Check if all subtasks are completed
	allCompleted := true
	for _, st := range subTasks {
		if !st.IsCompleted {
			allCompleted = false
			break
		}
	}

	// If all subtasks completed, mark parent task as completed
	if allCompleted && len(subTasks) > 0 {
		taskTime := time.Now()
		parentTask.CompletedAt = &taskTime
		parentTask.Status = "completed"

		_, err = u.outbound.Repository.Tasks.UpdateTask(ctx, tx, parentTask)
		if err != nil {
			u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: failed to update parent task: %v", err)
			tx.Rollback()
			return ucModel.SubTaskCompleteResponse{}, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CompleteSubTask: failed to commit transaction: %v", err)
		return ucModel.SubTaskCompleteResponse{}, err
	}

	// Invalidate caches after complete
	if err := u.outbound.Cache.SubtaskCache.InvalidateSubtask(ctx, completedSubTask.TaskID, completedSubTask.ID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] CompleteSubTask: failed to invalidate subtask cache: %v", err)
	}
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, parentTask.UserID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] CompleteSubTask: failed to invalidate task cache: %v", err)
	}

	// prepare response
	response.ID = completedSubTask.ID

	return response, nil
}

type ICompleteSubTask interface {
	CompleteSubTask(ctx context.Context, req ucModel.SubTaskCompleteRequest) (ucModel.SubTaskCompleteResponse, error)
}
