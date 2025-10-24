package usecase

import (
	"fmt"

	"todo-list-be/internal/usecase/shared"
	"todo-list-be/internal/usecase/subtasks"
	"todo-list-be/internal/usecase/tasks"
	"todo-list-be/internal/usecase/user"

	"go.uber.org/dig"
)

type (
	UseCase struct {
		dig.In

		Shared shared.UseCase

		User user.UseCase

		Tasks tasks.UseCase

		SubTasks subtasks.UseCase
	}
)

func Register(container *dig.Container) error {
	// Register Shared
	if err := container.Provide(shared.New); err != nil {
		return fmt.Errorf("[DI] failed to register Shared Use Case: %w", err)
	}

	// Register User
	if err := container.Provide(user.New); err != nil {
		return fmt.Errorf("[DI] failed to register User Use Case: %w", err)
	}

	// Register Tasks
	if err := container.Provide(tasks.New); err != nil {
		return fmt.Errorf("[DI] failed to register Tasks Use Case: %w", err)
	}

	// Register SubTasks
	if err := container.Provide(subtasks.New); err != nil {
		return fmt.Errorf("[DI] failed to register SubTasks Use Case: %w", err)
	}

	// You can register other use cases here as needed
	return nil
}
