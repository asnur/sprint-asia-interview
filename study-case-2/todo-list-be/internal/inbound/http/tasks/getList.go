package tasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/tasks"
	_ "todo-list-be/internal/usecase/model/tasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// GetListTask godoc
// @Summary Get list of tasks
// @Description Get paginated list of tasks for authenticated user with optional status filter
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Task Status" Enums(pending, in_progress, completed)
// @Success 200 {object} utils.Responses{data=tasks.TaskGetListResponse} "Tasks retrieved successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /tasks [get]
func (c *Controller) GetListTask(fCtx *fiber.Ctx) error {
	var req ibModel.GetListTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	getListResponse, err := c.UseCase.Tasks.GetListTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to get task list", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Task list retrieved successfully", getListResponse, nil)
}
