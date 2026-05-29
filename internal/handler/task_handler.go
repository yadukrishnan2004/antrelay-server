package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/yadukrishnan2004/antrelay-server/internal/service"
)


type TaskHandler struct {
	service *service.TaskService
}

func New(s *service.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

type createTaskRequest struct{
	FunctionName string  `json:"function_name"`
	Input json.RawMessage `json:"input"`
	MaxRetries int `json:"max_retries"`
}

// CreateTask handles POST /queues/{queue}/tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	queue := chi.URLParam(r, "queue")

	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w,http.StatusBadRequest, "invalid request body")
		return
	}

	t, err := h.service.CreateTask(req.FunctionName, req.Input, queue, req.MaxRetries)
	if err != nil {
		slog.Error("failed to create task","error",err)
		writeError(w,http.StatusBadRequest,err.Error())
		return 
	}

	slog.Info("task created", "task_id", t.ID, "function", t.FunctionName, "queue",queue)
	writeError(w, http.StatusCreated, t)
}


// NextTask handles GET /queues/{queue}/tasks/next
func (h *TaskHandler) NextTask(w http.ResponseWriter, r *http.Request) {
	queue := chi.URLParam(r, "queue")

	t, err := h.service.NextTask(queue)
	if err != nil {
		slog.Error("failed to fetch next task", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// no task available — return 204 No Content
	if t == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	slog.Info("task dispatched", "task_id", t.ID, "function", t.FunctionName, "queue", queue)
	writeJSON(w, http.StatusOK, t)
}



type saveResultRequest struct {
	Output  json.RawMessage `json:"output"`
	Error   string          `json:"error"`
	Success bool            `json:"success"`
} 


// SaveResult handles POST /tasks/{id}/result
func (h *TaskHandler) SaveResult(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	var req saveResultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.service.SaveResult(taskID, req.Output, req.Error, req.Success); err != nil {
		slog.Error("failed to save result", "task_id", taskID, "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	slog.Info("result saved", "task_id", taskID, "success", req.Success)
	w.WriteHeader(http.StatusOK)
}


// RequeueTask handles POST /tasks/{id}/requeue
func (h *TaskHandler) RequeueTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	if err := h.service.RequeueTask(taskID); err != nil {
		slog.Error("failed to requeue task", "task_id", taskID, "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	slog.Info("task requeued", "task_id", taskID)
	w.WriteHeader(http.StatusOK)
}


// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, Status int, message any){
	writeJSON(w, Status,map[string]any{"error":message})
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}