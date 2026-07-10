//go:build integration

package mysql

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

func TestUserRepo(t *testing.T) {
	cleanup(t)
	repo := NewUserRepo(testDB)
	ctx := context.Background()

	id, err := repo.Create(ctx, &domain.User{Email: "a@b.com", PasswordHash: "hash", Name: "A"})
	require.NoError(t, err)
	require.NotZero(t, id)

	// дубль email ловится UNIQUE индексом
	_, err = repo.Create(ctx, &domain.User{Email: "a@b.com", PasswordHash: "hash", Name: "A"})
	require.ErrorIs(t, err, domain.ErrConflict)

	u, err := repo.GetByEmail(ctx, "a@b.com")
	require.NoError(t, err)
	require.Equal(t, id, u.ID)
	require.Equal(t, "hash", u.PasswordHash)

	_, err = repo.GetByEmail(ctx, "ghost@b.com")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestTeamRepo(t *testing.T) {
	cleanup(t)
	teams := NewTeamRepo(testDB)
	users := NewUserRepo(testDB)
	ctx := context.Background()

	ownerID, err := users.Create(ctx, &domain.User{Email: "o@b.com", PasswordHash: "h", Name: "O"})
	require.NoError(t, err)

	teamID, err := teams.CreateWithOwner(ctx, "backend", ownerID)
	require.NoError(t, err)

	// транзакция создала и команду, и членство owner
	role, err := teams.RoleInTeam(ctx, teamID, ownerID)
	require.NoError(t, err)
	require.Equal(t, domain.RoleOwner, role)

	list, err := teams.ListByUser(ctx, ownerID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "backend", list[0].Name)

	memberID, err := users.Create(ctx, &domain.User{Email: "m@b.com", PasswordHash: "h", Name: "M"})
	require.NoError(t, err)

	require.NoError(t, teams.AddMember(ctx, teamID, memberID, domain.RoleMember))
	require.ErrorIs(t, teams.AddMember(ctx, teamID, memberID, domain.RoleMember), domain.ErrConflict)

	// FK не пустит членство в несуществующую команду
	require.Error(t, teams.AddMember(ctx, 99999, memberID, domain.RoleMember))
}

func TestTaskRepoUpdateWithHistory(t *testing.T) {
	cleanup(t)
	tasks := NewTaskRepo(testDB)
	ctx := context.Background()

	userID := mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('u@b.com','h','U')`)
	teamID := mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('t', ?)`, userID)
	mustExec(t, `INSERT INTO team_members (team_id, user_id, role) VALUES (?,?,'owner')`, teamID, userID)

	id, err := tasks.Create(ctx, &domain.Task{
		TeamID: teamID, CreatedBy: userID, Title: "old", Status: "todo", Priority: "medium",
	})
	require.NoError(t, err)

	task, err := tasks.GetByID(ctx, id)
	require.NoError(t, err)

	oldTitle, newTitle := task.Title, "new"
	task.Title = newTitle
	err = tasks.Update(ctx, task, []domain.TaskHistory{{
		TaskID: id, ChangedBy: &userID, FieldChanged: "title", OldValue: &oldTitle, NewValue: &newTitle,
	}})
	require.NoError(t, err)

	// изменение и история записались вместе
	got, err := tasks.GetByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "new", got.Title)

	history, err := tasks.History(ctx, id)
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, "title", history[0].FieldChanged)
	require.Equal(t, "old", *history[0].OldValue)
	require.Equal(t, "new", *history[0].NewValue)
}

func TestTaskRepoListFilterAndPagination(t *testing.T) {
	cleanup(t)
	tasks := NewTaskRepo(testDB)
	ctx := context.Background()

	userID := mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('u@b.com','h','U')`)
	teamID := mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('t', ?)`, userID)
	otherTeam := mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('t2', ?)`, userID)

	for i := 0; i < 5; i++ {
		status := "todo"
		if i%2 == 1 {
			status = "done"
		}
		mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority) VALUES (?,?,?,?, 'medium')`,
			teamID, userID, "task", status)
	}
	mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority) VALUES (?,?,?,'todo','medium')`,
		otherTeam, userID, "other team task")

	// фильтр по команде
	list, total, err := tasks.List(ctx, domain.TaskFilter{TeamID: teamID, Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.EqualValues(t, 5, total)
	require.Len(t, list, 5)

	// фильтр по статусу
	done := "done"
	list, total, err = tasks.List(ctx, domain.TaskFilter{TeamID: teamID, Status: &done, Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.EqualValues(t, 2, total)

	// пагинация: total весь, страница усечена
	list, total, err = tasks.List(ctx, domain.TaskFilter{TeamID: teamID, Page: 2, PageSize: 2})
	require.NoError(t, err)
	require.EqualValues(t, 5, total)
	require.Len(t, list, 2)
}

func TestCommentRepo(t *testing.T) {
	cleanup(t)
	comments := NewCommentRepo(testDB)
	ctx := context.Background()

	userID := mustExec(t, `INSERT INTO users (email, password_hash, name) VALUES ('u@b.com','h','U')`)
	teamID := mustExec(t, `INSERT INTO teams (name, created_by) VALUES ('t', ?)`, userID)
	taskID := mustExec(t, `INSERT INTO tasks (team_id, created_by, title, status, priority) VALUES (?,?,'t','todo','medium')`,
		teamID, userID)

	id, err := comments.Create(ctx, &domain.TaskComment{TaskID: taskID, UserID: userID, Content: "hello"})
	require.NoError(t, err)
	require.NotZero(t, id)

	list, err := comments.ListByTask(ctx, taskID, 1, 20)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "hello", list[0].Content)
}
