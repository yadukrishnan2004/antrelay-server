package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yadukrishnan2004/antrelay-server/internal/store"
)


type TaskService struct{
	store *store.TaskStore
}

func New(s *store.TaskStore) *TaskService{
	return &TaskService{store: s}
}

func (s *TaskService) CreateTask(functionName string, input []byte, queue string, maxRetries int) (*store.Task,error) {
	if functionName == "" {
		return nil, fmt.Errorf("service: function_name is required")
	}

	if queue == "" {
		return nil, fmt.Errorf("service: queue is required")
	}

	if maxRetries < 0 {
		return nil, fmt.Errorf("service: max_retries cannot be negative")
	}

	t := &store.Task{
		ID:           uuid.NewString(),
		FunctionName: functionName,
		Input:        input,
		Queue:        queue,
		MaxRetries:   maxRetries,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.store.CreateTask(t); err != nil {
		return nil, fmt.Errorf("service: failed to create task: %w", err)
	}
	return  t,nil
}

func (s *TaskService) NextTask(queue string) (*store.Task, error) {
	if queue == "" {
		return nil, fmt.Errorf("service: queue is required")
	}

	t, err := s.store.NextTask(queue)
	if err != nil {
		return nil, fmt.Errorf("service: failed to fetch next task: %w", err)
	}

	return t, nil
}

func (s *TaskService) SaveResult(taskID string, output []byte, errMsg string, success bool) error {
	if taskID == "" {
		return fmt.Errorf("service: task_id is required")
	}

	r := &store.Result{
		TaskID:    taskID,
		Output:    output,
		Error:     errMsg,
		Success:   success,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.store.SaveResult(r); err != nil {
		return fmt.Errorf("service: failed to save result: %w", err)
	}

	return nil
}

func (s *TaskService) RequeueTask(taskID string) error {
	if taskID == "" {
		return fmt.Errorf("service: task_id is required")
	}

	if err := s.store.RequeueTask(taskID); err != nil {
		return fmt.Errorf("service: failed to requeue task: %w", err)
	}

	return nil
}

//all the validation happence in the service layer the store layer only do the work

//handler  → parse HTTP request into Go types
//service  → validate those types, apply business rules
//store    → trust what service gives it, just save it