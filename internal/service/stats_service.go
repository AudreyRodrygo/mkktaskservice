package service

import (
	"context"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type StatsService struct {
	stats StatsRepository
}

func NewStatsService(stats StatsRepository) *StatsService {
	return &StatsService{stats: stats}
}

func (s *StatsService) TeamSummary(ctx context.Context, userID int64) ([]domain.TeamSummary, error) {
	return s.stats.TeamSummary(ctx, userID)
}

func (s *StatsService) TopCreators(ctx context.Context, userID int64) ([]domain.TopCreator, error) {
	return s.stats.TopCreators(ctx, userID)
}

func (s *StatsService) InvalidAssignees(ctx context.Context, userID int64) ([]domain.InvalidAssignee, error) {
	return s.stats.InvalidAssignees(ctx, userID)
}
