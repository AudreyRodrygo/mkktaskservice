package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/jwt"
)

func newAuthService() (*AuthService, *fakeUserRepo, *jwt.Manager) {
	users := newFakeUserRepo()
	tokens := jwt.NewManager("test-secret", time.Minute)
	return NewAuthService(users, tokens), users, tokens
}

func TestRegister(t *testing.T) {
	t.Parallel()
	svc, _, _ := newAuthService()

	u, err := svc.Register(context.Background(), "Liza@Example.com ", "supersecret1", "Liza")
	require.NoError(t, err)
	require.NotZero(t, u.ID)
	require.Equal(t, "liza@example.com", u.Email, "email нормализуется")
	require.NotEqual(t, "supersecret1", u.PasswordHash, "пароль не хранится открыто")
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("supersecret1")))
}

func TestRegisterDuplicateEmail(t *testing.T) {
	t.Parallel()
	svc, _, _ := newAuthService()

	_, err := svc.Register(context.Background(), "a@b.com", "supersecret1", "A")
	require.NoError(t, err)

	_, err = svc.Register(context.Background(), "a@b.com", "supersecret1", "A")
	require.ErrorIs(t, err, domain.ErrConflict)
}

func TestLogin(t *testing.T) {
	t.Parallel()
	svc, _, tokens := newAuthService()

	u, err := svc.Register(context.Background(), "a@b.com", "supersecret1", "A")
	require.NoError(t, err)

	token, err := svc.Login(context.Background(), "a@b.com", "supersecret1")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	id, err := tokens.Parse(token)
	require.NoError(t, err)
	require.Equal(t, u.ID, id)
}

func TestLoginWrongPassword(t *testing.T) {
	t.Parallel()
	svc, _, _ := newAuthService()

	_, err := svc.Register(context.Background(), "a@b.com", "supersecret1", "A")
	require.NoError(t, err)

	_, err = svc.Login(context.Background(), "a@b.com", "wrong-password")
	require.ErrorIs(t, err, domain.ErrUnauthorized)
}

// нет юзера и неверный пароль должны быть неотличимы
func TestLoginUnknownEmailSameError(t *testing.T) {
	t.Parallel()
	svc, _, _ := newAuthService()

	_, err := svc.Login(context.Background(), "ghost@b.com", "whatever123")
	require.ErrorIs(t, err, domain.ErrUnauthorized)
}
