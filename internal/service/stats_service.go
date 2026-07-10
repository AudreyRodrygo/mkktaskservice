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

func (s *StatsService) TeamSummary(ctx context.Context) ([]domain.TeamSummary, error) {
	return s.stats.TeamSummary(ctx)
}

func (s *StatsService) TopCreators(ctx context.Context) ([]domain.TopCreator, error) {
	return s.stats.TopCreators(ctx)
}

func (s *StatsService) InvalidAssignees(ctx context.Context) ([]domain.InvalidAssignee, error) {
	return s.stats.InvalidAssignees(ctx)
}
