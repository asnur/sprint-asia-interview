package subtasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) GetListSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) ([]model.SubTasks, error) {
	var subtaskList []model.SubTasks

	if err := orm.WithContext(ctx).Order("position ASC").Where(subtask).Find(&subtaskList).Error; err != nil {
		r.resource.Logger.Errorf("[SubTasksRepository] GetListSubTasks: %v", err)
		return []model.SubTasks{}, err
	}

	return subtaskList, nil
}

type IGetListSubTasks interface {
	GetListSubTasks(ctx context.Context, orm *gorm.DB, subtask model.SubTasks) ([]model.SubTasks, error)
}
