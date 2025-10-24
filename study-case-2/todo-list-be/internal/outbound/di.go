package outbound

import (
	"fmt"

	"todo-list-be/internal/outbound/cache"
	"todo-list-be/internal/outbound/repository"

	"go.uber.org/dig"
)

type (
	Outbound struct {
		dig.In

		Cache cache.Cache

		Repository repository.Repository
	}
)

func Register(container *dig.Container) error {
	// Register Cache
	if err := cache.Register(container); err != nil {
		return fmt.Errorf("[DI] failed to register cache: %w", err)
	}

	// Register Repository
	if err := repository.Register(container); err != nil {
		return fmt.Errorf("[DI] failed to register repositories: %w", err)
	}

	// You can register other outbound components here as needed
	return nil
}
