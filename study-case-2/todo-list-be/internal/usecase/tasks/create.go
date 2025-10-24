package tasks

import (
	"context"
	ucModel "todo-list-be/internal/usecase/model/tasks"
)

func (u *usecase) CreateTask(ctx context.Context, req ucModel.TaskCreateRequest) (ucModel.TaskCreateResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.TaskCreateResponse{}
	)

	// Create task in repository
	createdTask, err := u.outbound.Repository.Tasks.CreateTask(ctx, orm, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[TasksUseCase] CreateTask: %v", err)
		return ucModel.TaskCreateResponse{}, err
	}

	// Invalidate cache after create
	if err := u.outbound.Cache.TaskCache.InvalidateUserTasks(ctx, createdTask.UserID); err != nil {
		u.resource.Logger.Warnf("[TasksUseCase] CreateTask: failed to invalidate cache: %v", err)
	}

	// prepare response
	response.ID = createdTask.ID

	return response, nil
}

type ICreateTask interface {
	CreateTask(ctx context.Context, req ucModel.TaskCreateRequest) (ucModel.TaskCreateResponse, error)
}
