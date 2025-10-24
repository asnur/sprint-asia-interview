package user

import "todo-list-be/pkg/resource"

type (
	Repository interface {
		ICreate
		IGet
	}

	repository struct {
		resource resource.Resource
	}
)

func New(
	resource resource.Resource,
) Repository {
	return &repository{
		resource: resource,
	}
}
