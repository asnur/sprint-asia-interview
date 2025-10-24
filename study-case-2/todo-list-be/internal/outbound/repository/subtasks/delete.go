package subtasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) DeleteSubTasks(ctx context.Context, orm *gorm.DB, subtaskID int64) error {
	if err := orm.WithContext(ctx).Delete(&model.SubTasks{}, subtaskID).Error; err != nil {
		r.resource.Logger.Errorf("[SubTasksRepository] DeleteSubtask: %v", err)
		return err
	}

	return nil
}

type IDeleteSubtask interface {
	DeleteSubTasks(ctx context.Context, orm *gorm.DB, subtaskID int64) error
}
