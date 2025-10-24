package tasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) GetListTask(ctx context.Context, orm *gorm.DB, task model.Tasks) ([]model.Tasks, error) {
	var taskList []model.Tasks

	if err := orm.WithContext(ctx).
		Preload("SubTasks").
		Where(task).
		Order("priority ASC, created_at DESC").
		Find(&taskList).Error; err != nil {
		r.resource.Logger.Errorf("[TasksRepository] GetListTask: %v", err)
		return []model.Tasks{}, err
	}

	return taskList, nil
}

type IGetListTask interface {
	GetListTask(ctx context.Context, orm *gorm.DB, task model.Tasks) ([]model.Tasks, error)
}
