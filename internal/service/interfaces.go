package service

import (
	"context"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

// интерфейсы объявлены у потребителя (сервиса), реализации — в repository

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) (int64, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

type TeamRepository interface {
	CreateWithOwner(ctx context.Context, name string, ownerID int64) (int64, error)
	ListByUser(ctx context.Context, userID int64) ([]domain.TeamWithRole, error)
	GetByID(ctx context.Context, teamID int64) (*domain.Team, error)
	RoleInTeam(ctx context.Context, teamID, userID int64) (domain.Role, error)
	AddMember(ctx context.Context, teamID, userID int64, role domain.Role) error
}

type TaskRepository interface {
	Create(ctx context.Context, t *domain.Task) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Task, error)
	Update(ctx context.Context, t *domain.Task, history []domain.TaskHistory) error
	List(ctx context.Context, f domain.TaskFilter) ([]domain.Task, int64, error)
	History(ctx context.Context, taskID int64) ([]domain.TaskHistory, error)
}

type CommentRepository interface {
	Create(ctx context.Context, c *domain.TaskComment) (int64, error)
	ListByTask(ctx context.Context, taskID int64, page, pageSize int) ([]domain.TaskComment, error)
}

// TaskCache — кеш списков задач; реализация может быть no-op
type TaskCache interface {
	GetList(ctx context.Context, f domain.TaskFilter) ([]domain.Task, int64, bool)
	SetList(ctx context.Context, f domain.TaskFilter, tasks []domain.Task, total int64)
	InvalidateTeam(ctx context.Context, teamID int64)
}

// отчеты всегда ограничены командами вызывающего — чужие данные не отдаем
type StatsRepository interface {
	TeamSummary(ctx context.Context, userID int64) ([]domain.TeamSummary, error)
	TopCreators(ctx context.Context, userID int64) ([]domain.TopCreator, error)
	InvalidAssignees(ctx context.Context, userID int64) ([]domain.InvalidAssignee, error)
}
