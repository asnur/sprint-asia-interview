package tasks

import (
	"context"
	"fmt"
)

func (tc *cache) InvalidateTask(ctx context.Context, taskID int64) error {
	// We don't know the userID, so we need to delete by pattern
	// This is less efficient but ensures consistency
	pattern := fmt.Sprintf("task:user:*:id:%d", taskID)

	iter := tc.resource.Redis.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] InvalidateTask scan error: %v", err)
		return err
	}

	if len(keys) > 0 {
		if err := tc.resource.Redis.Del(ctx, keys...).Err(); err != nil {
			tc.resource.Logger.Errorf("[TaskCache] InvalidateTask delete error: %v", err)
			return err
		}
	}

	return nil
}

type IInvalidateTask interface {
	InvalidateTask(ctx context.Context, taskID int64) error
}
