package shared

import "todo-list-be/pkg/resource"

type (
	UseCase interface {
		IHashPassword
		ICheckPassword
		IAuthToken
		IValidateToken
	}

	usecase struct {
		resource resource.Resource
	}
)

func New(
	resource resource.Resource,
) UseCase {
	return &usecase{
		resource: resource,
	}
}
