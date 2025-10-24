package subtasks

import (
	"context"
	"encoding/json"
	"todo-list-be/internal/outbound/model"
)

func (sc *cache) SetSubtask(ctx context.Context, subtask *model.SubTasks) error {
	key := sc.subtaskKey(subtask.TaskID, subtask.ID)

	data, err := json.Marshal(subtask)
	if err != nil {
		sc.resource.Logger.Errorf("[SubtaskCache] SetSubtask marshal error: %v", err)
		return err
	}

	if err := sc.resource.Redis.Set(ctx, key, data, -1).Err(); err != nil {
		sc.resource.Logger.Errorf("[SubtaskCache] SetSubtask error: %v", err)
		return err
	}

	return nil
}

type ISetSubtask interface {
	SetSubtask(ctx context.Context, subtask *model.SubTasks) error
}
