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
