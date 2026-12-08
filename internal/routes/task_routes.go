package routes

import (
	"TodoAPI/internal/handler"
	"net/http"
)

func RegisterTaskRoutes(mux *http.ServeMux,taskHandler *handler.TaskHandler) {
	mux.HandleFunc("GET /tasks",taskHandler.GetTasks)

	mux.HandleFunc("GET /tasks/{id}",taskHandler.GetTaskById)

	mux.HandleFunc("POST /tasks",taskHandler.CreateTask)

	mux.HandleFunc("PATCH /tasks/{id}",taskHandler.UpdateTask)

	mux.HandleFunc("DELETE /tasks/{id}",taskHandler.DeleteTask)

}