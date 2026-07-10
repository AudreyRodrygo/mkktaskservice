package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/httpx"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/jwt"
)

type ctxKey int

const userIDKey ctxKey = iota

// Auth проверяет Bearer токен и кладет user id в контекст
func Auth(tokens *jwt.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const prefix = "Bearer "

			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, prefix) {
				httpx.WriteError(w, fmt.Errorf("missing bearer token: %w", domain.ErrUnauthorized))
				return
			}

			userID, err := tokens.Parse(strings.TrimPrefix(header, prefix))
			if err != nil {
				httpx.WriteError(w, fmt.Errorf("auth: %w", domain.ErrUnauthorized))
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserID(ctx context.Context) int64 {
	id, _ := ctx.Value(userIDKey).(int64)
	return id
}
