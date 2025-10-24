package subtasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/subtasks"
	_ "todo-list-be/internal/usecase/model/subtasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// CompleteSubTask godoc
// @Summary Mark subtask as complete
// @Description Mark a subtask as completed (parent task will auto-complete if all subtasks done)
// @Tags Subtasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Subtask ID"
// @Success 200 {object} utils.Responses{data=subtasks.SubTaskCompleteResponse} "Subtask completed successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "Subtask not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /subtasks/{id}/complete [post]
func (c *Controller) CompleteSubTask(fCtx *fiber.Ctx) error {
	var req ibModel.CompleteSubTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get UserID from JWT token
	userID, err := utils.GetUserID(fCtx)
	if err != nil {
		return utils.Response(fCtx, fiber.StatusUnauthorized, "Unauthorized", nil, err)
	}
	req.UserID = userID

	completeResponse, err := c.UseCase.SubTasks.CompleteSubTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to complete subtask", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Subtask completed successfully", completeResponse, nil)
}
