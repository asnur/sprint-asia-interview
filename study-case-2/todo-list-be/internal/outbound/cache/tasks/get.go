package tasks

import (
	"context"
	"encoding/json"
	"todo-list-be/internal/outbound/model"

	"github.com/redis/go-redis/v9"
)

func (tc *cache) GetTask(ctx context.Context, userID, taskID int64) (*model.Tasks, error) {
	var task model.Tasks
	key := tc.taskKey(userID, taskID)

	val, err := tc.resource.Redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, err // Cache miss
		}
		tc.resource.Logger.Errorf("[TaskCache] GetTask error: %v", err)
		return nil, err
	}

	if err := json.Unmarshal([]byte(val), &task); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] GetTask unmarshal error: %v", err)
		return nil, err
	}

	return &task, nil
}

type IGetTask interface {
	GetTask(ctx context.Context, userID, taskID int64) (*model.Tasks, error)
}
