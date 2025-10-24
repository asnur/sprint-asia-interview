package user

import (
	"context"

	ucSharedModel "todo-list-be/internal/usecase/model/shared"
	ucModel "todo-list-be/internal/usecase/model/user"
	pkgErr "todo-list-be/pkg/errors"
)

func (u *usecase) Login(ctx context.Context, req ucModel.LoginRequest) (ucModel.LoginResponse, error) {
	// Get Detail User
	user, err := u.Repository.User.Get(ctx, u.resource.Postgres.DB, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[UserUseCase] Login: %v", err)
		return ucModel.LoginResponse{}, pkgErr.ErrUserNotFound
	}

	// Validate user credentials
	validatyPassword, err := u.shared.CheckPassword(ctx, ucSharedModel.CheckPasswordRequest{HashedPassword: user.Password, Password: req.Password})
	if err != nil {
		u.resource.Logger.Errorf("[UserUseCase] Login: failed to check password: %v", err)
		return ucModel.LoginResponse{}, err
	}

	if !validatyPassword.IsValid {
		u.resource.Logger.Warnf("[UserUseCase] Login: Invalid password for user: %s", req.Username)
		return ucModel.LoginResponse{}, pkgErr.ErrInvalidPassword
	}

	// Generate JWT Token
	token, err := u.shared.AuthToken(ctx, ucSharedModel.AuthTokenRequest{
		UserId: user.ID,
	})
	if err != nil {
		u.resource.Logger.Errorf("[UserUseCase] Login: %v", err)
		return ucModel.LoginResponse{}, pkgErr.ErrUnauthorized
	}

	return ucModel.LoginResponse{
		AccessToken:  token.Token.AccessToken,
		RefreshToken: token.Token.RefreshToken,
	}, nil
}

type ILogin interface {
	Login(ctx context.Context, req ucModel.LoginRequest) (ucModel.LoginResponse, error)
}
