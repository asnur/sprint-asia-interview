package tasks

import (
	"context"
	"encoding/json"
	"todo-list-be/internal/outbound/model"
)

func (tc *cache) SetListTask(ctx context.Context, userID int64, status string, tasks []model.Tasks) error {
	key := tc.taskListKey(userID, status)

	data, err := json.Marshal(tasks)
	if err != nil {
		tc.resource.Logger.Errorf("[TaskCache] SetListTask marshal error: %v", err)
		return err
	}

	if err := tc.resource.Redis.Set(ctx, key, data, -1).Err(); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] SetListTask error: %v", err)
		return err
	}

	return nil
}

type ISetListTask interface {
	SetListTask(ctx context.Context, userID int64, status string, tasks []model.Tasks) error
}
