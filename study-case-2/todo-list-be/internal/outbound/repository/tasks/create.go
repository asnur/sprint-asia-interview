package tasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) CreateTask(ctx context.Context, orm *gorm.DB, task model.Tasks) (model.Tasks, error) {
	if err := orm.WithContext(ctx).Create(&task).Error; err != nil {
		r.resource.Logger.Errorf("[TasksRepository] CreateTask: %v", err)
		return model.Tasks{}, err
	}

	return task, nil
}

type ICreateTask interface {
	CreateTask(ctx context.Context, orm *gorm.DB, task model.Tasks) (model.Tasks, error)
}
