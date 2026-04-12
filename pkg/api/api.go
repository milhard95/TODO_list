package api

import (
	"github.com/go-chi/chi/v5"
)

func InitApi(r *chi.Mux) {

	r.Get("/api/nextdate", nextDayHandler)

	r.Post("/api/task", createTaskHandler)
	r.Get("/api/task", getTaskHandler)
	r.Delete("/api/task", deleteTaskHandler)
	r.Put("/api/task", updateTaskHandler)
	r.Post("/api/task/done", doneTaskHandler)

	r.Get("/api/tasks", tasksHandler)

}
