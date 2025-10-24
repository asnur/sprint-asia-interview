package user

import (
	ucModel "todo-list-be/internal/usecase/model/user" // used in code and swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/middleware"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// GetProfile godoc
// @Summary Get user profile
// @Description Get current authenticated user profile information
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Responses{data=ucModel.ProfileResponse} "Profile retrieved successfully"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "User not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /user/profile [get]
func (c *Controller) GetProfile(fCtx *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := middleware.GetUserID(fCtx)
	if !ok {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "User not authenticated", nil, nil)
	}

	// Here you would typically get user profile from database
	profile, err := c.UseCase.User.Profile(fCtx.UserContext(), ucModel.ProfileRequest{
		UserID: userID,
	})
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to retrieve profile", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Profile retrieved successfully", profile, nil)
}
