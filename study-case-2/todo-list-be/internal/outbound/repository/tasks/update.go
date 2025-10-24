package tasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) UpdateTask(ctx context.Context, orm *gorm.DB, task model.Tasks) (model.Tasks, error) {
	// Use Updates() instead of Save() to only update non-zero fields
	if err := orm.WithContext(ctx).Updates(&task).Error; err != nil {
		r.resource.Logger.Errorf("[TasksRepository] UpdateTask: %v", err)
		return model.Tasks{}, err
	}

	// Reload the task to get updated fields like UpdatedAt
	if err := orm.WithContext(ctx).Preload("SubTasks").First(&task, task.ID).Error; err != nil {
		r.resource.Logger.Errorf("[TasksRepository] UpdateTask - reload: %v", err)
		return model.Tasks{}, err
	}

	return task, nil
}

type IUpdateTask interface {
	UpdateTask(ctx context.Context, orm *gorm.DB, task model.Tasks) (model.Tasks, error)
}
