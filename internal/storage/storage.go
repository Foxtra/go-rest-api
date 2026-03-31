package storage

import (
	"errors"
	"sync"

	"tasks-api/internal/models"
)

type Storage interface {
	List() []models.Task
	Create(task models.Task) (models.Task, error)
	Get(id int) (models.Task, bool)
	Update(id int, task models.Task) (models.Task, error)
	Delete(id int) error
}

func New() Storage {
	return &MemoryStorage{
		tasks:  make([]models.Task, 0),
		nextID: 1,
	}
}

type MemoryStorage struct {
	mu     sync.RWMutex
	tasks  []models.Task
	nextID int
}

func (s *MemoryStorage) List() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Возвращаем копию, чтобы внешний код не мог менять внутренний слайс.
	tasksCopy := make([]models.Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	return tasksCopy
}

func (s *MemoryStorage) Create(task models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = s.nextID
	s.nextID++
	s.tasks = append(s.tasks, task)
	return task, nil
}

func (s *MemoryStorage) Get(id int) (models.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, t := range s.tasks {
		if t.ID == id {
			return t, true
		}
	}
	return models.Task{}, false
}

func (s *MemoryStorage) Update(id int, task models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			task.ID = id
			if task.CreatedAt == "" {
				task.CreatedAt = t.CreatedAt
			}
			s.tasks[i] = task
			return task, nil
		}
	}
	return models.Task{}, errors.New("task not found")
}

func (s *MemoryStorage) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("task not found")
}
