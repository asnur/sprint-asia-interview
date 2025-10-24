package cache

import (
	"fmt"
	"todo-list-be/internal/outbound/cache/subtasks"
	"todo-list-be/internal/outbound/cache/tasks"

	"go.uber.org/dig"
)

type (
	Cache struct {
		dig.In

		TaskCache tasks.Cache

		SubtaskCache subtasks.Cache
	}
)

func Register(container *dig.Container) error {
	// Register task cache
	if err := container.Provide(tasks.NewTaskCache); err != nil {
		return fmt.Errorf("[DI] failed to register TaskCache: %w", err)
	}

	// Register subtask cache
	if err := container.Provide(subtasks.NewSubtaskCache); err != nil {
		return fmt.Errorf("[DI] failed to register SubtaskCache: %w", err)
	}

	return nil
}
