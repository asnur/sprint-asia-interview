package tasks

import (
	"context"
	"fmt"
)

func (tc *cache) InvalidateUserTasks(ctx context.Context, userID int64) error {
	// Invalidate all list caches for this user
	pattern := fmt.Sprintf("task:user:%d:list:*", userID)

	iter := tc.resource.Redis.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		tc.resource.Logger.Errorf("[TaskCache] InvalidateUserTasks scan error: %v", err)
		return err
	}

	if len(keys) > 0 {
		if err := tc.resource.Redis.Del(ctx, keys...).Err(); err != nil {
			tc.resource.Logger.Errorf("[TaskCache] InvalidateUserTasks delete error: %v", err)
			return err
		}
	}

	return nil
}

type IInvalidateUserTasks interface {
	InvalidateUserTasks(ctx context.Context, userID int64) error
}
