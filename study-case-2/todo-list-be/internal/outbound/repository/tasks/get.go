package tasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) GetTask(ctx context.Context, orm *gorm.DB, task model.Tasks) (model.Tasks, error) {
	var taskData model.Tasks

	if err := orm.WithContext(ctx).Preload("SubTasks").Order("priority ASC").Where(task).First(&taskData).Error; err != nil {
		r.resource.Logger.Errorf("[TasksRepository] GetTask: %v", err)
		return model.Tasks{}, err
	}

	return taskData, nil
}

type IGetTask interface {
	GetTask(ctx context.Context, orm *gorm.DB, task model.Tasks) (model.Tasks, error)
}
