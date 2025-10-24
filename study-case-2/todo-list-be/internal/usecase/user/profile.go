package user

import (
	"context"
	"errors"

	ucModel "todo-list-be/internal/usecase/model/user"
	pkgErr "todo-list-be/pkg/errors"

	"gorm.io/gorm"
)

func (u *usecase) Profile(ctx context.Context, req ucModel.ProfileRequest) (ucModel.ProfileResponse, error) {
	var (
		orm      = u.resource.Postgres.DB
		response = ucModel.ProfileResponse{}
	)
	// Get user data from repository
	user, err := u.Repository.User.Get(ctx, orm, req.ToObUserModel())
	if err != nil {
		u.resource.Logger.Errorf("[UserUseCase] Profile: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.ProfileResponse{}, pkgErr.ErrUserNotFound
		}

		return ucModel.ProfileResponse{}, err
	}

	// prepare response
	response.ID = user.ID
	response.Username = user.Username
	response.Email = user.Email

	return response, nil
}

type IProfile interface {
	Profile(ctx context.Context, req ucModel.ProfileRequest) (ucModel.ProfileResponse, error)
}
