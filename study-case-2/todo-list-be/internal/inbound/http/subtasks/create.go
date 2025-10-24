package subtasks

import (
	ibModel "todo-list-be/internal/inbound/http/model/subtasks"
	_ "todo-list-be/internal/usecase/model/subtasks" // used in swagger documentation
	pkgErr "todo-list-be/pkg/errors"
	"todo-list-be/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// CreateSubTask godoc
// @Summary Create a new subtask
// @Description Create a new subtask for a task
// @Tags Subtasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ibModel.CreateSubTaskRequest true "Create SubTask Request (task_id and title required)"
// @Success 201 {object} utils.Responses{data=subtasks.SubTaskCreateResponse} "Subtask created successfully"
// @Failure 400 {object} utils.Responses "Invalid request"
// @Failure 401 {object} utils.Responses "Unauthorized"
// @Failure 404 {object} utils.Responses "Task not found"
// @Failure 500 {object} utils.Responses "Internal server error"
// @Router /subtasks [post]
func (c *Controller) CreateSubTask(fCtx *fiber.Ctx) error {
	var req ibModel.CreateSubTaskRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	createResponse, err := c.UseCase.SubTasks.CreateSubTask(fCtx.UserContext(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.ErrorResPonse(err)
		return utils.Response(fCtx, status, "Failed to create subtask", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusCreated, "Subtask created successfully", createResponse, nil)
}
