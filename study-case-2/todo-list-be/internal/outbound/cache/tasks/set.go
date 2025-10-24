package tasks

import (
	"context"
	"encoding/json"
	"todo-list-be/internal/outbound/model"
)

func (tc *cache) SetTask(ctx context.Context, task *model.Tasks) error {
	key := tc.taskKey(task.UserID, task.ID)

	data, err := json.Marshal(task)
	if err != nil {
		tc.resource.Logger.Errorf("[TaskCache] SetTask marshal error: %v", err)
		return err
	}

	if err := tc.resource.Redis.Set(ctx, key, data, -1).Err(); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] SetTask error: %v", err)
		return err
	}

	return nil
}

type ISetTask interface {
	SetTask(ctx context.Context, task *model.Tasks) error
}
