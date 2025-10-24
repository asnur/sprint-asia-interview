package user

import (
	ibModel "todo-list-be/internal/inbound/http/model/user"
	_ "todo-list-be/internal/usecase/model/user" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body ibModel.LoginRequest true "Login Request"
// @Success 200 {object} utils.Responses{data=user.LoginResponse} "Login successful"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Invalid credentials"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /user/login [post]
func (c *Controller) Login(fCtx *fiber.Ctx) error {
	var req ibModel.LoginRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	loginResponse, err := c.UseCase.User.Login(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)

		return utils.Response(fCtx, status, "Failed to login user", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "User logged in successfully", loginResponse, nil)
}
