package tasks

import (
	"todo-list-be/internal/outbound"
	"todo-list-be/pkg/resource"
)

type (
	UseCase interface {
		ICreateTask
		IUpdateTask
		IDeleteTask
		IGetListTask
		IGetTask
		ICompleteTask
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
