package http

import (
	"todo-list-be/internal/inbound/http/subtasks"
	"todo-list-be/internal/inbound/http/tasks"
	"todo-list-be/internal/inbound/http/user"

	"go.uber.org/dig"
)

type (
	Inbound struct {
		dig.In

		User user.Controller

		Tasks tasks.Controller

		SubTasks subtasks.Controller
	}
)
