package service

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/jwt"
)

type AuthService struct {
	users  UserRepository
	tokens *jwt.Manager
}

func NewAuthService(users UserRepository, tokens *jwt.Manager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, email, password, name string) (*domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("register: hash password: %w", err)
	}

	u := &domain.User{Email: email, PasswordHash: string(hash), Name: name}

	id, err := s.users.Create(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("register: %w", err)
	}
	u.ID = id
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	// одинаковый ответ на "нет юзера" и "не тот пароль" — защита от перебора email
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("login: %w", domain.ErrUnauthorized)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", fmt.Errorf("login: %w", domain.ErrUnauthorized)
	}

	token, err := s.tokens.Issue(u.ID)
	if err != nil {
		return "", fmt.Errorf("login: issue token: %w", err)
	}
	return token, nil
}
