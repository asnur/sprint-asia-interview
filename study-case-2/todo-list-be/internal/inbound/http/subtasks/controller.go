package subtasks

import (
	"todo-list-be/internal/usecase"
	"todo-list-be/pkg/resource"

	"go.uber.org/dig"
)

type (
	Controller struct {
		dig.In

		UseCase usecase.UseCase

		Resource resource.Resource
	}
)
