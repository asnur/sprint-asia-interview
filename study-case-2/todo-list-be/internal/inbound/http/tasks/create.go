package tasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/tasks"
	_ "todo-list-be/internal/usecase/model/tasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// CreateTask godoc
// @Summary Create a new task
// @Description Create a new task for the authenticated user
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ibModel.CreateTaskRequest true "Create Task Request (title, description, priority 1-5, deadline required)"
// @Success 201 {object} utils.Responses{data=tasks.TaskCreateResponse} "Task created successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /tasks [post]
func (c *Controller) CreateTask(fCtx *fiber.Ctx) error {
	var req ibModel.CreateTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	createResponse, err := c.UseCase.Tasks.CreateTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to create task", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusCreated, "Task created successfully", createResponse, nil)
}
