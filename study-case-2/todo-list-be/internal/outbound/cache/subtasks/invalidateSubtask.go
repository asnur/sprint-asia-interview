package subtasks

import (
	"context"
)

func (sc *cache) InvalidateSubtask(ctx context.Context, taskID, subtaskID int64) error {
	key := sc.subtaskKey(taskID, subtaskID)

	if err := sc.resource.Redis.Del(ctx, key).Err(); err != nil {
		sc.resource.Logger.Errorf("[SubtaskCache] InvalidateSubtask error: %v", err)
		return err
	}

	return nil
}

type IInvalidateSubtask interface {
	InvalidateSubtask(ctx context.Context, taskID, subtaskID int64) error
}
