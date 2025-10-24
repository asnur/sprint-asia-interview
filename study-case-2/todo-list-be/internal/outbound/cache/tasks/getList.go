package tasks

import (
	"context"
	"encoding/json"
	"todo-list-be/internal/outbound/model"

	"github.com/redis/go-redis/v9"
)

func (tc *cache) GetListTask(ctx context.Context, userID int64, status string) ([]model.Tasks, error) {
	var tasks []model.Tasks
	key := tc.taskListKey(userID, status)

	val, err := tc.resource.Redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, err // Cache miss
		}
		tc.resource.Logger.Errorf("[TaskCache] GetListTask error: %v", err)
		return nil, err
	}

	if err := json.Unmarshal([]byte(val), &tasks); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] GetListTask unmarshal error: %v", err)
		return nil, err
	}

	return tasks, nil
}

type IGetListTask interface {
	GetListTask(ctx context.Context, userID int64, status string) ([]model.Tasks, error)
}
