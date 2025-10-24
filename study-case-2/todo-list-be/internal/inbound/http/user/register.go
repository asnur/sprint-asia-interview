package user

import (
	ibModel "todo-list-be/internal/inbound/http/model/user"
	_ "todo-list-be/internal/usecase/model/user" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// Register godoc
// @Summary Register a new user
// @Description Register a new user account with username, email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body ibModel.RegisterRequest true "Register Request"
// @Success 201 {object} utils.Responses{data=user.RegisterResponse} "User registered successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 409 {object} utils.Responses "Username or email already exists"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /user/register [post]
func (c *Controller) Register(fCtx *fiber.Ctx) error {
	var req ibModel.RegisterRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	user, err := c.UseCase.User.Register(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)

		return utils.Response(fCtx, status, "Failed to register user", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusCreated, "User registered successfully", user, nil)
}
