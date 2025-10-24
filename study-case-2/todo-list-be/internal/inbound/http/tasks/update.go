package tasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/tasks"
	_ "todo-list-be/internal/usecase/model/tasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// UpdateTask godoc
// @Summary Update a task
// @Description Update task information (partial update supported). Status can be: pending, in_progress, or completed
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Param request body ibModel.UpdateTaskRequest true "Update Task Request (all fields optional)"
// @Success 200 {object} utils.Responses{data=tasks.TaskUpdateResponse} "Task updated successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "Task not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /tasks/{id} [put]
func (c *Controller) UpdateTask(fCtx *fiber.Ctx) error {
	var req ibModel.UpdateTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	updateResponse, err := c.UseCase.Tasks.UpdateTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to update task", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Task updated successfully", updateResponse, nil)
}
