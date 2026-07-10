package service

import (
	"context"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

// NoopTaskCache — заглушка кеша (для тестов и работы без Redis)
type NoopTaskCache struct{}

func (NoopTaskCache) GetList(ctx context.Context, f domain.TaskFilter) ([]domain.Task, int64, bool) {
	return nil, 0, false
}
func (NoopTaskCache) SetList(ctx context.Context, f domain.TaskFilter, tasks []domain.Task, total int64) {
}
func (NoopTaskCache) InvalidateTeam(ctx context.Context, teamID int64) {}
