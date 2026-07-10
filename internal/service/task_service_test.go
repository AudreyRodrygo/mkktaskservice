package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type taskEnv struct {
	svc   *TaskService
	teams *fakeTeamRepo
	tasks *fakeTaskRepo
	owner int64 // owner команды team
	memb  int64 // обычный member
	out   int64 // не член команды
	team  int64
}

func setupTasks(t *testing.T) taskEnv {
	t.Helper()
	teams := newFakeTeamRepo()
	tasks := newFakeTaskRepo()
	comments := newFakeCommentRepo()
	svc := NewTaskService(tasks, teams, comments, NoopTaskCache{})

	teamID, err := teams.CreateWithOwner(context.Background(), "backend", 1)
	require.NoError(t, err)
	require.NoError(t, teams.AddMember(context.Background(), teamID, 2, domain.RoleMember))

	return taskEnv{svc: svc, teams: teams, tasks: tasks, owner: 1, memb: 2, out: 99, team: teamID}
}

func TestCreateTaskRequiresMembership(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	_, err := e.svc.Create(context.Background(), e.out, e.team, "task", nil, "", nil)
	require.ErrorIs(t, err, domain.ErrForbidden)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "task", nil, "", nil)
	require.NoError(t, err)
	require.Equal(t, domain.TaskStatusTodo, task.Status)
	require.Equal(t, "medium", task.Priority)
}

func TestCreateTaskAssigneeMustBeMember(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	outsider := e.out
	_, err := e.svc.Create(context.Background(), e.owner, e.team, "task", nil, "", &outsider)
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	member := e.memb
	task, err := e.svc.Create(context.Background(), e.owner, e.team, "task", nil, "", &member)
	require.NoError(t, err)
	require.Equal(t, e.memb, *task.AssigneeID)
}

func TestUpdateForeignTaskForbiddenForMember(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.owner, e.team, "owners task", nil, "", nil)
	require.NoError(t, err)

	title := "hacked"
	_, err = e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{Title: &title})
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func TestUpdateOwnTaskAllowedForMember(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "my task", nil, "", nil)
	require.NoError(t, err)

	title := "renamed"
	updated, err := e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{Title: &title})
	require.NoError(t, err)
	require.Equal(t, "renamed", updated.Title)
}

func TestUpdateAnyTaskAllowedForAdmin(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "members task", nil, "", nil)
	require.NoError(t, err)

	title := "admin edit"
	_, err = e.svc.Update(context.Background(), e.owner, task.ID, TaskUpdate{Title: &title})
	require.NoError(t, err)
}

func TestUpdateStatusDoneSetsCompletedAt(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "task", nil, "", nil)
	require.NoError(t, err)
	require.Nil(t, task.CompletedAt)

	done := domain.TaskStatusDone
	updated, err := e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{Status: &done})
	require.NoError(t, err)
	require.NotNil(t, updated.CompletedAt, "completed_at ставится при переходе в done")

	// возврат из done снимает completed_at
	todo := domain.TaskStatusTodo
	updated, err = e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{Status: &todo})
	require.NoError(t, err)
	require.Nil(t, updated.CompletedAt)
}

func TestUpdateWritesHistory(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "old title", nil, "", nil)
	require.NoError(t, err)

	title := "new title"
	prio := "high"
	_, err = e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{Title: &title, Priority: &prio})
	require.NoError(t, err)

	history, err := e.svc.History(context.Background(), e.memb, task.ID)
	require.NoError(t, err)
	require.Len(t, history, 2, "по строке на каждое измененное поле")

	byField := map[string]domain.TaskHistory{}
	for _, h := range history {
		byField[h.FieldChanged] = h
	}
	require.Equal(t, "old title", *byField["title"].OldValue)
	require.Equal(t, "new title", *byField["title"].NewValue)
	require.Equal(t, "medium", *byField["priority"].OldValue)
	require.Equal(t, "high", *byField["priority"].NewValue)
	require.Equal(t, e.memb, *byField["title"].ChangedBy)
}

func TestUpdateNoChangesNoHistory(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "title", nil, "", nil)
	require.NoError(t, err)

	same := "title"
	_, err = e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{Title: &same})
	require.NoError(t, err)

	history, err := e.svc.History(context.Background(), e.memb, task.ID)
	require.NoError(t, err)
	require.Empty(t, history)
}

func TestUpdateAssigneeChecksMembership(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "task", nil, "", nil)
	require.NoError(t, err)

	outsider := e.out
	_, err = e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{AssigneeID: &outsider})
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	member := e.memb
	updated, err := e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{AssigneeID: &member})
	require.NoError(t, err)
	require.Equal(t, e.memb, *updated.AssigneeID)

	// 0 — снять исполнителя
	var unset int64 = 0
	updated, err = e.svc.Update(context.Background(), e.memb, task.ID, TaskUpdate{AssigneeID: &unset})
	require.NoError(t, err)
	require.Nil(t, updated.AssigneeID)
}

func TestListRequiresMembership(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	_, _, err := e.svc.List(context.Background(), e.out, domain.TaskFilter{TeamID: e.team, Page: 1, PageSize: 20})
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func TestCommentsRequireMembership(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "task", nil, "", nil)
	require.NoError(t, err)

	_, err = e.svc.AddComment(context.Background(), e.out, task.ID, "hello")
	require.ErrorIs(t, err, domain.ErrForbidden)

	c, err := e.svc.AddComment(context.Background(), e.memb, task.ID, "hello")
	require.NoError(t, err)
	require.NotZero(t, c.ID)

	list, err := e.svc.ListComments(context.Background(), e.owner, task.ID, 1, 20)
	require.NoError(t, err)
	require.Len(t, list, 1)
}

func TestListReturnsTeamTasks(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	_, err := e.svc.Create(context.Background(), e.memb, e.team, "one", nil, "", nil)
	require.NoError(t, err)
	_, err = e.svc.Create(context.Background(), e.owner, e.team, "two", nil, "high", nil)
	require.NoError(t, err)

	list, total, err := e.svc.List(context.Background(), e.memb, domain.TaskFilter{TeamID: e.team, Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	require.Len(t, list, 2)
}

func TestUpdateUnknownTask(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	title := "x"
	_, err := e.svc.Update(context.Background(), e.memb, 777, TaskUpdate{Title: &title})
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestHistoryUnknownTask(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	_, err := e.svc.History(context.Background(), e.memb, 777)
	require.ErrorIs(t, err, domain.ErrNotFound)

	_, err = e.svc.ListComments(context.Background(), e.memb, 777, 1, 20)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestHistoryRequiresMembership(t *testing.T) {
	t.Parallel()
	e := setupTasks(t)

	task, err := e.svc.Create(context.Background(), e.memb, e.team, "task", nil, "", nil)
	require.NoError(t, err)

	_, err = e.svc.History(context.Background(), e.out, task.ID)
	require.ErrorIs(t, err, domain.ErrForbidden)
}
