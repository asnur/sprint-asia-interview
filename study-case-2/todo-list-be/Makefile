STEP ?= -all

run:
	go run ./cmd/http/main.go

migrate:
	SQL_COMMAND=$(NAME) docker compose -f docker-compose-migrate.yml run --rm migrate

migrate.up:
	docker compose -f docker-compose-migrate.yml run --rm migrate-up
	
migrate.down:
	MIGRATION_STEP=$(STEP) docker compose -f docker-compose-migrate.yml run --rm migrate-down

# Build commands
build:
	go build -o bin/app ./cmd/http/main.go

clean:
	rm -rf bin/

# Docker commands
docker.build:
	docker build -t sprint-asia-todo .

docker.run:
	docker run -p 3030:3030 sprint-asia-todo

# Development commands
deps:
	go mod download
	go mod tidy

fmt:
	go fmt ./...

# Swagger documentation
swagger.install:
	go install github.com/swaggo/swag/cmd/swag@latest

swagger.generate:
	swag init -g cmd/http/main.go -o docs --parseDependency --parseInternal

swagger.fmt:
	swag fmt

swagger: swagger.generate
	@echo "Swagger documentation generated in docs/"