package config

import "todo-list-be/pkg/utils"

type (
	RedisConfig struct {
		Host     string `envconfig:"REDIS_HOST" required:"true"`
		Port     string `envconfig:"REDIS_PORT" required:"true"`
		Password string `envconfig:"REDIS_PASSWORD" default:""`
		DB       int    `envconfig:"REDIS_DB" default:"0"`
	}
)

func NewRedisConfig() (RedisConfig, error) {
	var config RedisConfig

	if err := utils.NewConfig(&config); err != nil {
		return RedisConfig{}, err
	}

	return config, nil
}
