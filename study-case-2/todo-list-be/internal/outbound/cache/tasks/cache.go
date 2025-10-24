package tasks

import (
	"fmt"
	"todo-list-be/pkg/resource"
)

type (
	Cache interface {
		IGetTask
		ISetTask
		IGetListTask
		ISetListTask
		IInvalidateTask
		IInvalidateUserTasks
		IInvalidateAllTaskCaches
	}

	cache struct {
		resource resource.Resource
	}
)

func NewTaskCache(resource resource.Resource) Cache {
	return &cache{
		resource: resource,
	}
}

// Cache key generators
func (tc *cache) taskKey(userID, taskID int64) string {
	return fmt.Sprintf("task:user:%d:id:%d", userID, taskID)
}

func (tc *cache) taskListKey(userID int64, status string) string {
	if status == "" {
		return fmt.Sprintf("task:user:%d:list:all", userID)
	}
	return fmt.Sprintf("task:user:%d:list:status:%s", userID, status)
}

func (tc *cache) taskPatternKey(userID int64) string {
	return fmt.Sprintf("task:user:%d:*", userID)
}
