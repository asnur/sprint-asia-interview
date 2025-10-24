package main

import (
	"fmt"

	"todo-list-be/internal/inbound"
	"todo-list-be/pkg/di"
	"todo-list-be/pkg/resource"
)

// @title Todo List API
// @version 1.0
// @description This is a todo list management API with authentication
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@todolist.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:3030
// @BasePath /sprint-asia-todo/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Init Container
	container, err := di.Container()
	if err != nil {
		panic(err)
	}

	err = container.Invoke(func(resource resource.Resource, inbound inbound.Inbound) error {
		// Initialize Routes
		inbound.Http.Routes(resource.Server.App)

		// Start Server
		if err := resource.Server.Start(); err != nil {
			return fmt.Errorf("failed to start server: %w", err)
		}

		return nil
	})
	if err != nil {
		panic(err)
	}
}
