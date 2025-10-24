package subtasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) GetSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) (model.SubTasks, error) {
	var subtaskData model.SubTasks

	if err := orm.WithContext(ctx).Order("position ASC").Where(subtask).First(&subtaskData).Error; err != nil {
		r.resource.Logger.Errorf("[SubTasksRepository] GetSubTasks: %v", err)
		return model.SubTasks{}, err
	}

	return subtaskData, nil
}

type IGetSubTasks interface {
	GetSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) (model.SubTasks, error)
}
