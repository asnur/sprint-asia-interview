package inbound

import (
	"todo-list-be/internal/inbound/http"

	"go.uber.org/dig"
)

type (
	Inbound struct {
		dig.In

		Http http.Inbound
	}
)
