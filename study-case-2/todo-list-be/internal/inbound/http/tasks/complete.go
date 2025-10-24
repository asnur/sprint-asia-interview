package tasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/tasks"
	_ "todo-list-be/internal/usecase/model/tasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// CompleteTask godoc
// @Summary Mark task as complete
// @Description Mark a task as completed (all subtasks must be completed first)
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Success 200 {object} utils.Responses{data=tasks.TaskCompleteResponse} "Task completed successfully"
// @Failure 400 {object} utils.Responses "Invalid request or incomplete subtasks"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "Task not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /tasks/{id}/complete [post]
func (c *Controller) CompleteTask(fCtx *fiber.Ctx) error {
	var req ibModel.CompleteTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	completeResponse, err := c.UseCase.Tasks.CompleteTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to complete task", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Task completed successfully", completeResponse, nil)
}
