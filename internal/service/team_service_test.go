package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

func setupTeams(t *testing.T) (*TeamService, *fakeTeamRepo, *fakeUserRepo, *fakeEmailSender) {
	t.Helper()
	teams := newFakeTeamRepo()
	users := newFakeUserRepo()
	sender := &fakeEmailSender{}
	return NewTeamService(teams, users, sender), teams, users, sender
}

func addUser(t *testing.T, users *fakeUserRepo, email string) int64 {
	t.Helper()
	id, err := users.Create(context.Background(), &domain.User{Email: email, Name: email})
	require.NoError(t, err)
	return id
}

func TestCreateTeamMakesOwner(t *testing.T) {
	t.Parallel()
	svc, teams, users, _ := setupTeams(t)
	uid := addUser(t, users, "owner@x.com")

	team, err := svc.Create(context.Background(), uid, "backend")
	require.NoError(t, err)

	role, err := teams.RoleInTeam(context.Background(), team.ID, uid)
	require.NoError(t, err)
	require.Equal(t, domain.RoleOwner, role)
}

func TestInviteByMemberForbidden(t *testing.T) {
	t.Parallel()
	svc, teams, users, _ := setupTeams(t)
	owner := addUser(t, users, "owner@x.com")
	member := addUser(t, users, "member@x.com")
	invitee := addUser(t, users, "new@x.com")
	_ = invitee

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)
	require.NoError(t, teams.AddMember(context.Background(), team.ID, member, domain.RoleMember))

	err = svc.Invite(context.Background(), member, team.ID, "new@x.com", "")
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func TestInviteByOutsiderForbidden(t *testing.T) {
	t.Parallel()
	svc, _, users, _ := setupTeams(t)
	owner := addUser(t, users, "owner@x.com")
	outsider := addUser(t, users, "outsider@x.com")
	addUser(t, users, "new@x.com")

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)

	err = svc.Invite(context.Background(), outsider, team.ID, "new@x.com", "")
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func TestInviteByAdmin(t *testing.T) {
	t.Parallel()
	svc, teams, users, sender := setupTeams(t)
	owner := addUser(t, users, "owner@x.com")
	admin := addUser(t, users, "admin@x.com")
	invitee := addUser(t, users, "new@x.com")

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)
	require.NoError(t, teams.AddMember(context.Background(), team.ID, admin, domain.RoleAdmin))

	require.NoError(t, svc.Invite(context.Background(), admin, team.ID, "new@x.com", ""))

	role, err := teams.RoleInTeam(context.Background(), team.ID, invitee)
	require.NoError(t, err)
	require.Equal(t, domain.RoleMember, role)
	require.Equal(t, 1, sender.sent)
}

func TestOnlyOwnerGrantsAdmin(t *testing.T) {
	t.Parallel()
	svc, teams, users, _ := setupTeams(t)
	owner := addUser(t, users, "owner@x.com")
	admin := addUser(t, users, "admin@x.com")
	addUser(t, users, "new@x.com")

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)
	require.NoError(t, teams.AddMember(context.Background(), team.ID, admin, domain.RoleAdmin))

	err = svc.Invite(context.Background(), admin, team.ID, "new@x.com", domain.RoleAdmin)
	require.ErrorIs(t, err, domain.ErrForbidden)

	require.NoError(t, svc.Invite(context.Background(), owner, team.ID, "new@x.com", domain.RoleAdmin))
}

func TestInviteDuplicate(t *testing.T) {
	t.Parallel()
	svc, _, users, _ := setupTeams(t)
	owner := addUser(t, users, "owner@x.com")
	addUser(t, users, "new@x.com")

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)

	require.NoError(t, svc.Invite(context.Background(), owner, team.ID, "new@x.com", ""))
	err = svc.Invite(context.Background(), owner, team.ID, "new@x.com", "")
	require.ErrorIs(t, err, domain.ErrConflict)
}

func TestInviteUnknownUser(t *testing.T) {
	t.Parallel()
	svc, _, users, _ := setupTeams(t)
	owner := addUser(t, users, "owner@x.com")

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)

	err = svc.Invite(context.Background(), owner, team.ID, "ghost@x.com", "")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

// сбой почты не должен ронять приглашение
func TestInviteEmailFailureIsNotFatal(t *testing.T) {
	t.Parallel()
	svc, teams, users, sender := setupTeams(t)
	sender.failed = true
	owner := addUser(t, users, "owner@x.com")
	invitee := addUser(t, users, "new@x.com")

	team, err := svc.Create(context.Background(), owner, "backend")
	require.NoError(t, err)

	require.NoError(t, svc.Invite(context.Background(), owner, team.ID, "new@x.com", ""))

	_, err = teams.RoleInTeam(context.Background(), team.ID, invitee)
	require.NoError(t, err, "членство создано несмотря на сбой почты")
}

func TestListMine(t *testing.T) {
	t.Parallel()
	svc, _, users, _ := setupTeams(t)
	uid := addUser(t, users, "owner@x.com")

	_, err := svc.Create(context.Background(), uid, "backend")
	require.NoError(t, err)
	_, err = svc.Create(context.Background(), uid, "frontend")
	require.NoError(t, err)

	teams, err := svc.ListMine(context.Background(), uid)
	require.NoError(t, err)
	require.Len(t, teams, 2)
}
