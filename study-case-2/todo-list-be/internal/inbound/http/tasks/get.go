package tasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/tasks"
	_ "todo-list-be/internal/usecase/model/tasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// GetTask godoc
// @Summary Get task by ID
// @Description Get detailed information of a specific task
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Success 200 {object} utils.Responses{data=tasks.TaskGetResponse} "Task retrieved successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "Task not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /tasks/{id} [get]
func (c *Controller) GetTask(fCtx *fiber.Ctx) error {
	var req ibModel.GetTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	getResponse, err := c.UseCase.Tasks.GetTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to get task", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Task retrieved successfully", getResponse, nil)
}
