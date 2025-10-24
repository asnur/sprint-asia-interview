package tasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/tasks"
	_ "todo-list-be/internal/usecase/model/tasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// DeleteTask godoc
// @Summary Delete a task
// @Description Delete a task and all its subtasks
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Success 200 {object} utils.Responses{data=tasks.TaskDeleteResponse} "Task deleted successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "Task not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /tasks/{id} [delete]
func (c *Controller) DeleteTask(fCtx *fiber.Ctx) error {
	var req ibModel.DeleteTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	deleteResponse, err := c.UseCase.Tasks.DeleteTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to delete task", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Task deleted successfully", deleteResponse, nil)
}
