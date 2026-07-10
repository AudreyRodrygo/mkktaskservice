package domain

import "time"

type Task struct {
	ID          int64
	TeamID      int64
	CreatedBy   int64
	Title       string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Status      string
	Priority    string
	AssigneeID  *int64
	CompletedAt *time.Time
}

type TaskHistory struct {
	ID           int64
	TaskID       int64
	ChangedBy    *int64
	FieldChanged string
	OldValue     *string
	NewValue     *string
	ChangedAt    time.Time
}

type TaskComment struct {
	ID        int64
	TaskID    int64
	UserID    int64
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const (
	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "in_progress"
	TaskStatusDone       = "done"
)

type TaskFilter struct {
	TeamID     int64
	Status     *string
	AssigneeID *int64
	Page       int
	PageSize   int
}
