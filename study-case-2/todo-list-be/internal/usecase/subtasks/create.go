package subtasks

import (
	"context"
	"errors"
	ucModel "todo-list-be/internal/usecase/model/subtasks"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) CreateSubTask(ctx context.Context, req ucModel.SubTaskCreateRequest) (ucModel.SubTaskCreateResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.SubTaskCreateResponse{}
	)

	tx := orm.Begin()
	if err := tx.Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CreateSubTask: failed to begin transaction: %v", err)
		return ucModel.SubTaskCreateResponse{}, err
	}

	// Validate parent task exists
	parentTask, err := u.outbound.Repository.Tasks.GetTask(ctx, tx, req.ToTaskObModel())
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CreateSubTask: parent task not found: %v", err)
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.SubTaskCreateResponse{}, pkgErr.ErrTaskNotFound
		}

		return ucModel.SubTaskCreateResponse{}, err
	}

	// Create subtask in repository
	createdSubTask, err := u.outbound.Repository.SubTasks.CreateSubTasks(ctx, tx, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CreateSubTask: %v", err)
		tx.Rollback()
		return ucModel.SubTaskCreateResponse{}, err
	}

	if err := tx.Commit().Error; err != nil {
		u.resource.Logger.Errorf("[SubTasksUseCase] CreateSubTask: failed to commit transaction: %v", err)
		return ucModel.SubTaskCreateResponse{}, err
	}

	// Invalidate caches after create
	if err := u.outbound.Cache.SubtaskCache.InvalidateTaskSubtasks(ctx, createdSubTask.TaskID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] CreateSubTask: failed to invalidate subtask cache: %v", err)
	}
	if err := u.outbound.Cache.TaskCache.InvalidateAllTaskCaches(ctx, parentTask.UserID); err != nil {
		u.resource.Logger.Warnf("[SubTasksUseCase] CreateSubTask: failed to invalidate task cache: %v", err)
	}

	// prepare response
	response.ID = createdSubTask.ID

	return response, nil
}

type ICreateSubTask interface {
	CreateSubTask(ctx context.Context, req ucModel.SubTaskCreateRequest) (ucModel.SubTaskCreateResponse, error)
}
