package user

import obModel "todo-list-be/internal/outbound/model"

type (
	ProfileRequest struct {
		UserID int64 `json:"user_id"`
	}

	ProfileResponse struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
	}
)

func (u ProfileRequest) ToObUserModel() obModel.Users {
	return obModel.Users{
		ID: u.UserID,
	}
}
