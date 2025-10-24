package subtasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) CreateSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) (model.SubTasks, error) {
	if err := orm.WithContext(ctx).Create(&subtask).Error; err != nil {
		r.resource.Logger.Errorf("[SubTasksRepository] CreateSubtask: %v", err)
		return model.SubTasks{}, err
	}

	return subtask, nil
}

type ICreateSubtask interface {
	CreateSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) (model.SubTasks, error)
}
