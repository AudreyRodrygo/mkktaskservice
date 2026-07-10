package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type TaskService struct {
	tasks    TaskRepository
	teams    TeamRepository
	comments CommentRepository
	cache    TaskCache
}

func NewTaskService(tasks TaskRepository, teams TeamRepository, comments CommentRepository, cache TaskCache) *TaskService {
	return &TaskService{tasks: tasks, teams: teams, comments: comments, cache: cache}
}

// TaskUpdate: nil — поле не меняем; AssigneeID = 0 — снять исполнителя
type TaskUpdate struct {
	Title       *string
	Description *string
	Status      *string
	Priority    *string
	AssigneeID  *int64
}

func (s *TaskService) memberRole(ctx context.Context, teamID, userID int64) (domain.Role, error) {
	role, err := s.teams.RoleInTeam(ctx, teamID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", domain.ErrForbidden
		}
		return "", err
	}
	return role, nil
}

func (s *TaskService) Create(ctx context.Context, userID int64, teamID int64, title string, description *string, priority string, assigneeID *int64) (*domain.Task, error) {
	if _, err := s.memberRole(ctx, teamID, userID); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	// исполнитель обязан быть членом команды
	if assigneeID != nil {
		if _, err := s.teams.RoleInTeam(ctx, teamID, *assigneeID); err != nil {
			return nil, fmt.Errorf("create task: assignee is not a team member: %w", domain.ErrInvalidInput)
		}
	}

	if priority == "" {
		priority = "medium"
	}

	t := &domain.Task{
		TeamID:      teamID,
		CreatedBy:   userID,
		AssigneeID:  assigneeID,
		Title:       title,
		Description: description,
		Status:      domain.TaskStatusTodo,
		Priority:    priority,
	}

	id, err := s.tasks.Create(ctx, t)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	// перечитываем: created_at/updated_at проставляет база
	created, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	s.invalidate(ctx, teamID)
	return created, nil
}

func (s *TaskService) List(ctx context.Context, userID int64, f domain.TaskFilter) ([]domain.Task, int64, error) {
	if _, err := s.memberRole(ctx, f.TeamID, userID); err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}

	if tasks, total, ok := s.cache.GetList(ctx, f); ok {
		return tasks, total, nil
	}

	tasks, total, err := s.tasks.List(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	s.cache.SetList(ctx, f, tasks, total)
	return tasks, total, nil
}

func (s *TaskService) Update(ctx context.Context, userID, taskID int64, upd TaskUpdate) (*domain.Task, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	role, err := s.memberRole(ctx, t.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	// member может менять только свою задачу, owner/admin — любую
	if !role.AtLeast(domain.RoleAdmin) {
		mine := t.CreatedBy == userID || (t.AssigneeID != nil && *t.AssigneeID == userID)
		if !mine {
			return nil, fmt.Errorf("update task: not your task: %w", domain.ErrForbidden)
		}
	}

	var history []domain.TaskHistory
	record := func(field string, oldV, newV *string) {
		history = append(history, domain.TaskHistory{
			TaskID:       t.ID,
			ChangedBy:    &userID,
			FieldChanged: field,
			OldValue:     oldV,
			NewValue:     newV,
		})
	}
	strPtr := func(s string) *string { return &s }
	int64Str := func(v *int64) *string {
		if v == nil {
			return nil
		}
		return strPtr(strconv.FormatInt(*v, 10))
	}

	if upd.Title != nil && *upd.Title != t.Title {
		record("title", strPtr(t.Title), upd.Title)
		t.Title = *upd.Title
	}
	if upd.Description != nil && (t.Description == nil || *upd.Description != *t.Description) {
		record("description", t.Description, upd.Description)
		t.Description = upd.Description
	}
	if upd.Priority != nil && *upd.Priority != t.Priority {
		record("priority", strPtr(t.Priority), upd.Priority)
		t.Priority = *upd.Priority
	}
	if upd.Status != nil && *upd.Status != t.Status {
		record("status", strPtr(t.Status), upd.Status)
		// completed_at ставится только при переходе в done
		if *upd.Status == domain.TaskStatusDone {
			now := time.Now()
			t.CompletedAt = &now
		} else {
			t.CompletedAt = nil
		}
		t.Status = *upd.Status
	}
	if upd.AssigneeID != nil {
		var newAssignee *int64
		if *upd.AssigneeID != 0 { // 0 — снять исполнителя
			if _, err := s.teams.RoleInTeam(ctx, t.TeamID, *upd.AssigneeID); err != nil {
				return nil, fmt.Errorf("update task: assignee is not a team member: %w", domain.ErrInvalidInput)
			}
			newAssignee = upd.AssigneeID
		}
		oldStr, newStr := int64Str(t.AssigneeID), int64Str(newAssignee)
		changed := (oldStr == nil) != (newStr == nil) || (oldStr != nil && *oldStr != *newStr)
		if changed {
			record("assignee_id", oldStr, newStr)
			t.AssigneeID = newAssignee
		}
	}

	if len(history) == 0 {
		return t, nil
	}

	if err := s.tasks.Update(ctx, t, history); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	s.invalidate(ctx, t.TeamID)
	return t, nil
}

func (s *TaskService) History(ctx context.Context, userID, taskID int64) ([]domain.TaskHistory, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("task history: %w", err)
	}
	if _, err := s.memberRole(ctx, t.TeamID, userID); err != nil {
		return nil, fmt.Errorf("task history: %w", err)
	}
	return s.tasks.History(ctx, taskID)
}

func (s *TaskService) AddComment(ctx context.Context, userID, taskID int64, content string) (*domain.TaskComment, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("add comment: %w", err)
	}
	if _, err := s.memberRole(ctx, t.TeamID, userID); err != nil {
		return nil, fmt.Errorf("add comment: %w", err)
	}

	c := &domain.TaskComment{TaskID: taskID, UserID: userID, Content: content}
	id, err := s.comments.Create(ctx, c)
	if err != nil {
		return nil, fmt.Errorf("add comment: %w", err)
	}
	c.ID = id
	return c, nil
}

func (s *TaskService) ListComments(ctx context.Context, userID, taskID int64, page, pageSize int) ([]domain.TaskComment, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	if _, err := s.memberRole(ctx, t.TeamID, userID); err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	return s.comments.ListByTask(ctx, taskID, page, pageSize)
}

func (s *TaskService) invalidate(ctx context.Context, teamID int64) {
	s.cache.InvalidateTeam(ctx, teamID)
}
