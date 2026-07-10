package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type fakeStatsRepo struct{}

func (fakeStatsRepo) TeamSummary(ctx context.Context, userID int64) ([]domain.TeamSummary, error) {
	return []domain.TeamSummary{{TeamID: 1, TeamName: "A", Members: 2, DoneLast7Days: 1}}, nil
}
func (fakeStatsRepo) TopCreators(ctx context.Context, userID int64) ([]domain.TopCreator, error) {
	return []domain.TopCreator{{TeamID: 1, UserID: 1, TasksCreated: 3, Rank: 1}}, nil
}
func (fakeStatsRepo) InvalidAssignees(ctx context.Context, userID int64) ([]domain.InvalidAssignee, error) {
	return nil, nil
}

func TestStatsService(t *testing.T) {
	t.Parallel()
	svc := NewStatsService(fakeStatsRepo{})
	ctx := context.Background()

	summary, err := svc.TeamSummary(ctx, 1)
	require.NoError(t, err)
	require.Len(t, summary, 1)

	top, err := svc.TopCreators(ctx, 1)
	require.NoError(t, err)
	require.Len(t, top, 1)

	invalid, err := svc.InvalidAssignees(ctx, 1)
	require.NoError(t, err)
	require.Empty(t, invalid)
}
