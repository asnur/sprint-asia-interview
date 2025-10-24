package http

import (
	"todo-list-be/pkg/middleware"

	"github.com/gofiber/fiber/v2"

	_ "todo-list-be/docs" // swagger docs

	fiberSwagger "github.com/swaggo/fiber-swagger"
)

func (i Inbound) Routes(c *fiber.App) {
	// Swagger documentation route
	c.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Register user routes
	service := c.Group("sprint-asia-todo")
	v1 := service.Group("v1")

	// User routes
	user := v1.Group("user")
	user.Post("/register", i.User.Register)
	user.Post("/login", i.User.Login)

	// Protected routes - require authentication
	authMiddleware := middleware.AuthMiddleware(i.User.UseCase.Shared)
	user.Get("/profile", authMiddleware, i.User.GetProfile)

	// Tasks routes - all protected
	tasksGroup := v1.Group("tasks", authMiddleware)
	tasksGroup.Post("/", i.Tasks.CreateTask)
	tasksGroup.Get("/", i.Tasks.GetListTask)
	tasksGroup.Get("/:id", i.Tasks.GetTask)
	tasksGroup.Put("/:id", i.Tasks.UpdateTask)
	tasksGroup.Delete("/:id", i.Tasks.DeleteTask)
	tasksGroup.Post("/:id/complete", i.Tasks.CompleteTask)

	// SubTasks routes - all protected
	subTasksGroup := v1.Group("subtasks", authMiddleware)
	subTasksGroup.Post("/", i.SubTasks.CreateSubTask)
	subTasksGroup.Put("/:id", i.SubTasks.UpdateSubTask)
	subTasksGroup.Delete("/:id", i.SubTasks.DeleteSubTask)
	subTasksGroup.Post("/:id/complete", i.SubTasks.CompleteSubTask)

}
