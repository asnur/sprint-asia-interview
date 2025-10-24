package tasks

import "todo-list-be/pkg/resource"

type (
	Repository interface {
		ICreateTask
		IUpdateTask
		IDeleteTask
		IGetListTask
		IGetTask
	}

	repository struct {
		resource resource.Resource
	}
)

func Newrepository(
	resource resource.Resource,
) Repository {
	return &repository{
		resource: resource,
	}
}
