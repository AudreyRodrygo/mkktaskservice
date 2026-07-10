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
	ID          int64
	TaskID      int64
	FieldCanged string
	ChangedAt   *int64
	ChangedBy   *int64
	OldValue    *string
	NewValue    *string
}

type TaskComment struct {
	ID        int64
	TaskID    int64
	UserID    int64
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}
