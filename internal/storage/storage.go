package storage

import (
	"context"
	"errors"

	"task-tracker/internal/dto"
)

var ErrTaskNotFound = errors.New("task not found")

type Storage interface {
	CreateTask(ctx context.Context, task dto.Task) (dto.Task, error)
	ListTasks(ctx context.Context) ([]dto.Task, error)
	GetTask(ctx context.Context, id int) (dto.Task, error)
	UpdateTask(ctx context.Context, task dto.Task) error
	DeleteTask(ctx context.Context, id int) error
}
