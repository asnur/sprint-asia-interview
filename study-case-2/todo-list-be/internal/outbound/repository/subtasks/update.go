package subtasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) UpdateSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) (model.SubTasks, error) {
	if err := orm.WithContext(ctx).Updates(&subtask).Error; err != nil {
		r.resource.Logger.Errorf("[SubTasksRepository] UpdateSubtask: %v", err)
		return model.SubTasks{}, err
	}

	// Reload the subtask to get updated fields like UpdatedAt
	if err := orm.WithContext(ctx).First(&subtask, subtask.ID).Error; err != nil {
		r.resource.Logger.Errorf("[SubTasksRepository] UpdateSubtask - reload: %v", err)
		return model.SubTasks{}, err
	}

	return subtask, nil
}

type IUpdateSubtask interface {
	UpdateSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) (model.SubTasks, error)
}
