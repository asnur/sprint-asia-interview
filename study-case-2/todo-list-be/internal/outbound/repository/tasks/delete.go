package tasks

import (
	"context"
	"todo-list-be/internal/outbound/model"

	"gorm.io/gorm"
)

func (r *repository) DeleteTask(ctx context.Context, orm *gorm.DB, taskID int64) error {
	if err := orm.WithContext(ctx).Delete(&model.Tasks{}, taskID).Error; err != nil {
		r.resource.Logger.Errorf("[TasksRepository] DeleteTask: %v", err)
		return err
	}

	return nil
}

type IDeleteTask interface {
	DeleteTask(ctx context.Context, orm *gorm.DB, taskID int64) error
}
