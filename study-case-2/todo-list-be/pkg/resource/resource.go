package resource

import (
	"todo-list-be/pkg/config"
	"todo-list-be/pkg/resource/injection"

	"go.uber.org/dig"
)

type Resource struct {
	dig.In

	// Config
	AppConfig config.AppConfig

	ServerConfig config.ServerConfig

	PostgresConfig config.PostgresConfig

	TokenConfig config.TokenConfig

	// Resources
	Server injection.Server

	Postgres injection.SQL

	Redis injection.Redis

	Logger injection.Logger

	Jwt injection.Jwt
}
