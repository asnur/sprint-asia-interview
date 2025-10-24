package subtasks

import (
	"context"
	"encoding/json"
	"todo-list-be/internal/outbound/model"

	"github.com/redis/go-redis/v9"
)

func (sc *cache) GetSubtask(ctx context.Context, taskID, subtaskID int64) (*model.SubTasks, error) {
	var subtask model.SubTasks
	key := sc.subtaskKey(taskID, subtaskID)

	val, err := sc.resource.Redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, err // Cache miss
		}
		sc.resource.Logger.Errorf("[SubtaskCache] GetSubtask error: %v", err)
		return nil, err
	}

	if err := json.Unmarshal([]byte(val), &subtask); err != nil {
		sc.resource.Logger.Errorf("[SubtaskCache] GetSubtask unmarshal error: %v", err)
		return nil, err
	}

	return &subtask, nil
}

type IGetSubtask interface {
	GetSubtask(ctx context.Context, taskID, subtaskID int64) (*model.SubTasks, error)
}
