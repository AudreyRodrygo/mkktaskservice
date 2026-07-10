package handler

import (
	"time"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type registerRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	Name     string `json:"name" validate:"required,min=1,max=255"`
}

type userResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type createTeamRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type teamResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type inviteRequest struct {
	Email string `json:"email" validate:"required,email"`
	Role  string `json:"role" validate:"omitempty,oneof=member admin"`
}

type createTaskRequest struct {
	TeamID      int64   `json:"team_id" validate:"required"`
	Title       string  `json:"title" validate:"required,min=1,max=255"`
	Description *string `json:"description"`
	Priority    string  `json:"priority" validate:"omitempty,oneof=low medium high"`
	AssigneeID  *int64  `json:"assignee_id"`
}

type updateTaskRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description"`
	Status      *string `json:"status" validate:"omitempty,oneof=todo in_progress done"`
	Priority    *string `json:"priority" validate:"omitempty,oneof=low medium high"`
	AssigneeID  *int64  `json:"assignee_id"` // 0 — снять исполнителя
}

type taskResponse struct {
	ID          int64      `json:"id"`
	TeamID      int64      `json:"team_id"`
	CreatedBy   int64      `json:"created_by"`
	AssigneeID  *int64     `json:"assignee_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type taskListResponse struct {
	Items    []taskResponse `json:"items"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

type historyResponse struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	ChangedBy *int64    `json:"changed_by"`
	Field     string    `json:"field"`
	OldValue  *string   `json:"old_value"`
	NewValue  *string   `json:"new_value"`
	ChangedAt time.Time `json:"changed_at"`
}

type commentRequest struct {
	Content string `json:"content" validate:"required,min=1,max=10000"`
}

type commentResponse struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	UserID    int64     `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func toTaskResponse(t *domain.Task) taskResponse {
	return taskResponse{
		ID: t.ID, TeamID: t.TeamID, CreatedBy: t.CreatedBy, AssigneeID: t.AssigneeID,
		Title: t.Title, Description: t.Description, Status: t.Status, Priority: t.Priority,
		CompletedAt: t.CompletedAt, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

type teamSummaryResponse struct {
	TeamID        int64  `json:"team_id"`
	TeamName      string `json:"team_name"`
	Members       int64  `json:"members"`
	DoneLast7Days int64  `json:"done_last_7_days"`
}

type topCreatorResponse struct {
	TeamID       int64  `json:"team_id"`
	TeamName     string `json:"team_name"`
	UserID       int64  `json:"user_id"`
	UserName     string `json:"user_name"`
	TasksCreated int64  `json:"tasks_created"`
	Rank         int    `json:"rank"`
}

type invalidAssigneeResponse struct {
	TaskID     int64  `json:"task_id"`
	Title      string `json:"title"`
	TeamID     int64  `json:"team_id"`
	AssigneeID int64  `json:"assignee_id"`
}
