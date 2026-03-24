package service

import (
	"errors"
	"strings"
	"time"

	"taskflow/model"
	"taskflow/repository"
	"taskflow/upload"

	"github.com/google/uuid"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidInput = errors.New("invalid input")
)

type TaskService struct {
	repo    *repository.TaskRepository
	storage *upload.Storage
}

func NewTaskService(repo *repository.TaskRepository, storage *upload.Storage) *TaskService {
	return &TaskService{repo: repo, storage: storage}
}

func (s *TaskService) ListTasks() ([]model.Task, error) {
	return s.repo.FindAll()
}

func (s *TaskService) CreateTask(req *model.CreateTaskRequest) (*model.Task, error) {
	task := &model.Task{
		ID:          uuid.New().String(),
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Priority:    model.PriorityMedium,
		Status:      model.StatusTodo,
		Tags:        []string{},
		Images:      []string{},
		CreatedAt:  time.Now(),
		UpdatedAt:   time.Now(),
	}

	if req.Priority != "" && model.Priority(req.Priority).IsValid() {
		task.Priority = model.Priority(req.Priority)
	}
	if req.Status != "" && model.Status(req.Status).IsValid() {
		task.Status = model.Status(req.Status)
	}
	if req.Tags != nil {
		task.Tags = req.Tags
	}
	if req.Images != nil {
		task.Images = req.Images
	}

	if task.Title == "" {
		return nil, ErrInvalidInput
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) UpdateTask(id string, req *model.UpdateTaskRequest) (*model.Task, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrTaskNotFound
	}

	if req.Title != "" {
		task.Title = strings.TrimSpace(req.Title)
		if task.Title == "" {
			return nil, ErrInvalidInput
		}
	}
	task.Description = req.Description
	if req.Priority != "" {
		if !model.Priority(req.Priority).IsValid() {
			return nil, ErrInvalidInput
		}
		task.Priority = model.Priority(req.Priority)
	}
	if req.Status != "" {
		if !model.Status(req.Status).IsValid() {
			return nil, ErrInvalidInput
		}
		task.Status = model.Status(req.Status)
	}
	if req.Tags != nil {
		task.Tags = req.Tags
	}
	if req.Images != nil {
		task.Images = req.Images
	}
	task.UpdatedAt = time.Now()

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) DeleteTask(id string) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return ErrTaskNotFound
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	if s.storage != nil && len(task.Images) > 0 {
		s.storage.DeleteFiles([]string(task.Images))
	}
	return nil
}

func (s *TaskService) ChangeStatus(id string, newStatus string) (*model.Task, error) {
	if !model.Status(newStatus).IsValid() {
		return nil, ErrInvalidInput
	}

	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrTaskNotFound
	}

	task.Status = model.Status(newStatus)
	task.UpdatedAt = time.Now()

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) GetTask(id string) (*model.Task, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

// CleanupOldTasks deletes tasks created more than 1 year ago and their images.
// Returns the number of tasks deleted.
func (s *TaskService) CleanupOldTasks() (int, error) {
	cutoff := time.Now().AddDate(-1, 0, 0)
	tasks, err := s.repo.FindOlderThan(cutoff)
	if err != nil {
		return 0, err
	}
	if len(tasks) == 0 {
		return 0, nil
	}

	ids := make([]string, 0, len(tasks))
	var allImages []string
	for _, t := range tasks {
		ids = append(ids, t.ID)
		allImages = append(allImages, []string(t.Images)...)
	}

	if err := s.repo.DeleteMany(ids); err != nil {
		return 0, err
	}
	if s.storage != nil && len(allImages) > 0 {
		s.storage.DeleteFiles(allImages)
	}
	return len(ids), nil
}
