package repository

import (
	"fmt"

	"todo-list-be/internal/outbound/repository/subtasks"
	"todo-list-be/internal/outbound/repository/tasks"
	"todo-list-be/internal/outbound/repository/user"

	"go.uber.org/dig"
)

type (
	Repository struct {
		dig.In

		Tasks tasks.Repository

		SubTasks subtasks.Repository

		User user.Repository
	}
)

func Register(container *dig.Container) error {
	// Register Tasks Repository
	if err := container.Provide(tasks.Newrepository); err != nil {
		return fmt.Errorf("[DI] failed to register Tasks Repository: %w", err)
	}
	// Register SubTasks Repository
	if err := container.Provide(subtasks.Newrepository); err != nil {
		return fmt.Errorf("[DI] failed to register SubTasks Repository: %w", err)
	}
	// Register User Repository
	if err := container.Provide(user.New); err != nil {
		return fmt.Errorf("[DI] failed to register User Repository: %w", err)
	}

	return nil
}
