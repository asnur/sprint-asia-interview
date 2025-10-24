package user

import (
	"todo-list-be/internal/outbound"
	"todo-list-be/internal/usecase/shared"
	"todo-list-be/pkg/resource"
)

type (
	UseCase interface {
		IRegister
		ILogin
		IProfile
	}

	usecase struct {
		outbound.Outbound
		shared   shared.UseCase
		resource resource.Resource
	}
)

func New(
	shared shared.UseCase,
	resource resource.Resource,
	outbound outbound.Outbound,
) UseCase {
	return &usecase{
		Outbound: outbound,
		shared:   shared,
		resource: resource,
	}
}
