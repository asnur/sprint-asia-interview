package di

import (
	"todo-list-be/internal/outbound"
	"todo-list-be/internal/usecase"
	"todo-list-be/pkg/config"
	"todo-list-be/pkg/resource"

	"go.uber.org/dig"
)

func Container() (*dig.Container, error) {
	container := dig.New()

	// Register Config
	if err := config.Register(container); err != nil {
		return nil, err
	}

	// Register Resource
	if err := resource.Register(container); err != nil {
		return nil, err
	}

	// Register Outbound
	if err := outbound.Register(container); err != nil {
		return nil, err
	}

	// Register Use Cases
	if err := usecase.Register(container); err != nil {
		return nil, err
	}

	return container, nil
}
