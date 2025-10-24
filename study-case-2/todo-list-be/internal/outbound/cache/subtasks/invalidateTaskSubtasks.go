package subtasks

import (
	"context"
)

func (sc *cache) InvalidateTaskSubtasks(ctx context.Context, taskID int64) error {
	// Invalidate all subtasks for this task
	pattern := sc.subtaskPatternKey(taskID)

	iter := sc.resource.Redis.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		sc.resource.Logger.Errorf("[SubtaskCache] InvalidateTaskSubtasks scan error: %v", err)
		return err
	}

	if len(keys) > 0 {
		if err := sc.resource.Redis.Del(ctx, keys...).Err(); err != nil {
			sc.resource.Logger.Errorf("[SubtaskCache] InvalidateTaskSubtasks delete error: %v", err)
			return err
		}
	}

	return nil
}

type IInvalidateTaskSubtasks interface {
	InvalidateTaskSubtasks(ctx context.Context, taskID int64) error
}
