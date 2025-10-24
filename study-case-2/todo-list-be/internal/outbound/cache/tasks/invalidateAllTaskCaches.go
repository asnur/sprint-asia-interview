package tasks

import (
	"context"
)

func (tc *cache) InvalidateAllTaskCaches(ctx context.Context, userID int64) error {
	// Invalidate everything related to this user's tasks
	pattern := tc.taskPatternKey(userID)

	iter := tc.resource.Redis.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] InvalidateAllTaskCaches scan error: %v", err)
		return err
	}

	if len(keys) > 0 {
		if err := tc.resource.Redis.Del(ctx, keys...).Err(); err != nil {
			tc.resource.Logger.Errorf("[TaskCache] InvalidateAllTaskCaches delete error: %v", err)
			return err
		}
	}

	return nil
}

type IInvalidateAllTaskCaches interface {
	InvalidateAllTaskCaches(ctx context.Context, userID int64) error
}
