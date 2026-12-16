package storage

import (
	"context"
	"sort"
	"sync"
	"time"

	"task-tracker/internal/dto"
)

type MemoryStorage struct {
	mu     sync.RWMutex
	tasks  map[int]dto.Task
	nextID int
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		tasks:  make(map[int]dto.Task),
		nextID: 1,
	}
}

func (s *MemoryStorage) CreateTask(ctx context.Context, task dto.Task) (dto.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return dto.Task{}, err
	}

	task.ID = s.nextID
	task.CreatedAt = time.Now()
	task.UpdatedAt = task.CreatedAt
	s.tasks[task.ID] = task
	s.nextID++
	return task, nil
}

func (s *MemoryStorage) GetTask(ctx context.Context, id int) (dto.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if err := ctx.Err(); err != nil {
		return dto.Task{}, err
	}

	task, ok := s.tasks[id]
	if !ok {
		return dto.Task{}, ErrTaskNotFound
	}
	return task, nil
}

func (s *MemoryStorage) UpdateTask(ctx context.Context, task dto.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	oldTask, ok := s.tasks[task.ID]
	if !ok {
		return ErrTaskNotFound
	}
	task.CreatedAt = oldTask.CreatedAt
	task.UpdatedAt = time.Now()
	s.tasks[task.ID] = task
	return nil
}

func (s *MemoryStorage) DeleteTask(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	_, ok := s.tasks[id]
	if !ok {
		return ErrTaskNotFound
	}
	delete(s.tasks, id)
	return nil
}

func (s *MemoryStorage) ListTasks(ctx context.Context) ([]dto.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tasks := make([]dto.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	return tasks, nil
}
