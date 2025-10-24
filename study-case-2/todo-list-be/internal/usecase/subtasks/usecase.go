package subtasks

import (
	"todo-list-be/internal/outbound"
	"todo-list-be/pkg/resource"
)

type (
	UseCase interface {
		ICreateSubTask
		IUpdateSubTask
		IDeleteSubTask
		ICompleteSubTask
	}

	usecase struct {
		outbound outbound.Outbound
		resource resource.Resource
	}
)

func New(
	outbound outbound.Outbound,
	resource resource.Resource,
) UseCase {
	return &usecase{
		outbound: outbound,
		resource: resource,
	}
}
