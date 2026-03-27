package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"tasks-service/internal/client"
	"tech-ip-sem2/shared/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DueDate     string    `json:"due_date"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TaskService struct {
	authClient *client.AuthClient
	tasks      map[string]Task
	mu         sync.RWMutex
	logger     *zap.Logger
}

func NewTaskService(authClient *client.AuthClient, logger *zap.Logger) *TaskService {
	return &TaskService{
		authClient: authClient,
		tasks:      make(map[string]Task),
		logger:     logger.With(zap.String("component", "service")),
	}
}

func (s *TaskService) Create(ctx context.Context, token string, title, description, dueDate string) (Task, error) {
	requestID, _ := ctx.Value(logger.RequestIDKey{}).(string)
	log := s.logger.With(
		zap.String("request_id", requestID),
		zap.String("operation", "create"),
	)

	log.Debug("Verifying token via gRPC")

	username, err := s.authClient.VerifyToken(ctx, token)
	if err != nil {
		log.Error("Token verification failed", zap.Error(err))
		return Task{}, fmt.Errorf("auth failed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task := Task{
		ID:          "t_" + uuid.New().String()[:8],
		Title:       title,
		Description: description,
		DueDate:     dueDate,
		Done:        false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	s.tasks[task.ID] = task

	log.Info("Task created",
		zap.String("task_id", task.ID),
		zap.String("title", title),
		zap.String("username", username))

	return task, nil
}

func (s *TaskService) GetAll(ctx context.Context, token string) ([]Task, error) {
	requestID, _ := ctx.Value(logger.RequestIDKey{}).(string)
	log := s.logger.With(
		zap.String("request_id", requestID),
		zap.String("operation", "get_all"),
	)

	log.Debug("Verifying token via gRPC")

	_, err := s.authClient.VerifyToken(ctx, token)
	if err != nil {
		log.Error("Token verification failed", zap.Error(err))
		return nil, fmt.Errorf("auth failed: %w", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	log.Debug("Tasks retrieved", zap.Int("count", len(tasks)))
	return tasks, nil
}

func (s *TaskService) GetByID(ctx context.Context, token, id string) (Task, error) {
	requestID, _ := ctx.Value(logger.RequestIDKey{}).(string)
	log := s.logger.With(
		zap.String("request_id", requestID),
		zap.String("operation", "get_by_id"),
		zap.String("task_id", id),
	)

	log.Debug("Verifying token via gRPC")

	_, err := s.authClient.VerifyToken(ctx, token)
	if err != nil {
		log.Error("Token verification failed", zap.Error(err))
		return Task{}, fmt.Errorf("auth failed: %w", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		log.Warn("Task not found")
		return Task{}, fmt.Errorf("task not found")
	}

	log.Debug("Task retrieved")
	return task, nil
}

func (s *TaskService) Update(ctx context.Context, token, id string, title *string, done *bool) (Task, error) {
	requestID, _ := ctx.Value(logger.RequestIDKey{}).(string)
	log := s.logger.With(
		zap.String("request_id", requestID),
		zap.String("operation", "update"),
		zap.String("task_id", id),
	)

	log.Debug("Verifying token via gRPC")

	_, err := s.authClient.VerifyToken(ctx, token)
	if err != nil {
		log.Error("Token verification failed", zap.Error(err))
		return Task{}, fmt.Errorf("auth failed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		log.Warn("Task not found")
		return Task{}, fmt.Errorf("task not found")
	}

	if title != nil {
		log.Debug("Updating title", zap.String("old_title", task.Title), zap.String("new_title", *title))
		task.Title = *title
	}
	if done != nil {
		log.Debug("Updating done status", zap.Bool("old_done", task.Done), zap.Bool("new_done", *done))
		task.Done = *done
	}
	task.UpdatedAt = time.Now()

	s.tasks[id] = task

	log.Info("Task updated")
	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, token, id string) error {
	requestID, _ := ctx.Value(logger.RequestIDKey{}).(string)
	log := s.logger.With(
		zap.String("request_id", requestID),
		zap.String("operation", "delete"),
		zap.String("task_id", id),
	)

	log.Debug("Verifying token via gRPC")

	_, err := s.authClient.VerifyToken(ctx, token)
	if err != nil {
		log.Error("Token verification failed", zap.Error(err))
		return fmt.Errorf("auth failed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		log.Warn("Task not found")
		return fmt.Errorf("task not found")
	}

	delete(s.tasks, id)
	log.Info("Task deleted")
	return nil
}
