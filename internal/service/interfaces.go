package service

import (
	"context"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

// что нужно сервису от хранилища пользователей
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) (int64, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}
