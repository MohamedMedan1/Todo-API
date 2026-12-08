package routes

import (
	"TodoAPI/internal/handler"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, taskHandler *handler.TaskHandler) {
	RegisterTaskRoutes(mux, taskHandler)
}