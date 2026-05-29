package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/yadukrishnan2004/antrelay-server/internal/handler"
	"github.com/yadukrishnan2004/antrelay-server/internal/service"
	"github.com/yadukrishnan2004/antrelay-server/internal/store"
)

func main() {

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	taskStore, err := store.New("antrelay.db")
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}

	// service layer — business logic
	taskService := service.New(taskStore)

	// handler layer — HTTP
	taskHandler := handler.New(taskService)

	// router
	r := chi.NewRouter()


	// middleware — logs every request automatically
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)


	// routes
	r.Post("/queues/{queue}/tasks", taskHandler.CreateTask)
	r.Get("/queues/{queue}/tasks/next", taskHandler.NextTask)
	r.Post("/tasks/{id}/result", taskHandler.SaveResult)
	r.Post("/tasks/{id}/requeue", taskHandler.RequeueTask)

	slog.Info("server starting", "addr", ":8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}

}