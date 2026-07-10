//go:build integration

package mysql

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// сценарий: команда A (2 участника, есть done за неделю), команда B (1 участник, задач нет)
func seedStats(t *testing.T) (u1, u2, u3, teamA, teamB int64) {
	t.Helper()
	cleanup(t)

	u1 = mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('u1@b.com','h','User One')`)
	u2 = mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('u2@b.com','h','User Two')`)
	u3 = mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('u3@b.com','h','User Three')`)

	teamA = mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('team A', ?)`, u1)
	teamB = mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('team B', ?)`, u3)

	mustExec(t, `INSERT INTO team_members (team_id, user_id, role) VALUES (?,?,'owner')`, teamA, u1)
	mustExec(t, `INSERT INTO team_members (team_id, user_id, role) VALUES (?,?,'member')`, teamA, u2)
	mustExec(t, `INSERT INTO team_members (team_id, user_id, role) VALUES (?,?,'owner')`, teamB, u3)

	// done вчера — попадает в 7 дней
	mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority, completed_at)
		VALUES (?,?,'fresh done','done','medium', NOW() - INTERVAL 1 DAY)`, teamA, u1)
	// done 8 дней назад — не попадает
	mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority, completed_at)
		VALUES (?,?,'old done','done','medium', NOW() - INTERVAL 8 DAY)`, teamA, u1)
	// не done
	mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority)
		VALUES (?,?,'in work','todo','medium')`, teamA, u2)

	return
}

func TestTeamSummary(t *testing.T) {
	u1, _, u3, teamA, teamB := seedStats(t)
	repo := NewStatsRepo(testDB)
	ctx := context.Background()

	// u1 видит только команду A
	items, err := repo.TeamSummary(ctx, u1)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, teamA, items[0].TeamID)
	require.EqualValues(t, 2, items[0].Members, "участники не задваиваются от JOIN с задачами")
	require.EqualValues(t, 1, items[0].DoneLast7Days, "done старше 7 дней не считается")

	// команда без задач не пропадает и дает нули
	items, err = repo.TeamSummary(ctx, u3)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, teamB, items[0].TeamID)
	require.EqualValues(t, 1, items[0].Members)
	require.EqualValues(t, 0, items[0].DoneLast7Days)
}

func TestTopCreators(t *testing.T) {
	u1, u2, _, teamA, _ := seedStats(t)
	repo := NewStatsRepo(testDB)
	ctx := context.Background()

	// u1 создал 2 задачи, u2 — 1 (из seedStats), все за последний месяц
	items, err := repo.TopCreators(ctx, u1)
	require.NoError(t, err)
	require.Len(t, items, 2)

	require.Equal(t, teamA, items[0].TeamID)
	require.Equal(t, u1, items[0].UserID)
	require.EqualValues(t, 2, items[0].TasksCreated)
	require.Equal(t, 1, items[0].Rank)

	require.Equal(t, u2, items[1].UserID)
	require.EqualValues(t, 1, items[1].TasksCreated)
	require.Equal(t, 2, items[1].Rank)
}

func TestTopCreatorsLimitsToThree(t *testing.T) {
	cleanup(t)
	repo := NewStatsRepo(testDB)
	ctx := context.Background()

	owner := mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('o@b.com','h','O')`)
	team := mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('big', ?)`, owner)
	mustExec(t, `INSERT INTO team_members (team_id, user_id, role) VALUES (?,?,'owner')`, team, owner)

	// 4 автора с разным числом задач: в топ должны попасть только 3
	for i := 1; i <= 4; i++ {
		u := mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES (CONCAT('c',?,'@b.com'),'h','C')`, i)
		mustExec(t, `INSERT INTO team_members (team_id, user_id, role) VALUES (?,?,'member')`, team, u)
		for j := 0; j < i; j++ {
			mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority) VALUES (?,?,'t','todo','medium')`, team, u)
		}
	}

	items, err := repo.TopCreators(ctx, owner)
	require.NoError(t, err)
	require.Len(t, items, 3, "ровно топ-3 на команду")
	require.EqualValues(t, 4, items[0].TasksCreated)
	require.EqualValues(t, 3, items[1].TasksCreated)
	require.EqualValues(t, 2, items[2].TasksCreated)
}

func TestInvalidAssignees(t *testing.T) {
	u1, _, u3, teamA, _ := seedStats(t)
	repo := NewStatsRepo(testDB)
	ctx := context.Background()

	// на консистентных данных запрос пуст
	items, err := repo.InvalidAssignees(ctx, u1)
	require.NoError(t, err)
	require.Empty(t, items)

	// ломаем данные: назначаем исполнителем не-члена команды (u3 не в team A)
	broken := mustExec(t, `INSERT INTO tasks (team_id, created_by, assignee_id, title, status, priority)
		VALUES (?,?,?,'broken','todo','medium')`, teamA, u1, u3)

	items, err = repo.InvalidAssignees(ctx, u1)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, broken, items[0].TaskID)
	require.Equal(t, u3, items[0].AssigneeID)
}
