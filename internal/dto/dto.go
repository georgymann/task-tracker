package dto

import "time"

const (
	StatusToDo Status = "todo"
	StatusWip  Status = "in_progress"
	StatusDone Status = "done"
)

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	IsCompleted bool      `json:"is_completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Priority    int       `json:"priority"`
	Status      Status    `json:"status"`
}

type Status = string
