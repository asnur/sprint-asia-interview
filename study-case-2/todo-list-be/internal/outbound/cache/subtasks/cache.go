package subtasks

import (
	"fmt"
	"todo-list-be/pkg/resource"
)

type (
	Cache interface {
		IGetSubtask
		ISetSubtask
		IInvalidateSubtask
		IInvalidateTaskSubtasks
	}

	cache struct {
		resource resource.Resource
	}
)

func NewSubtaskCache(resource resource.Resource) Cache {
	return &cache{
		resource: resource,
	}
}

// Cache key generators
func (sc *cache) subtaskKey(taskID, subtaskID int64) string {
	return fmt.Sprintf("subtask:task:%d:id:%d", taskID, subtaskID)
}

func (sc *cache) subtaskPatternKey(taskID int64) string {
	return fmt.Sprintf("subtask:task:%d:*", taskID)
}
