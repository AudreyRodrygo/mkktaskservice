package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

// ручные фейки вместо моков — проще читать

type fakeUserRepo struct {
	byEmail map[string]*domain.User
	nextID  int64
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{byEmail: map[string]*domain.User{}}
}

func (f *fakeUserRepo) Create(ctx context.Context, u *domain.User) (int64, error) {
	if _, ok := f.byEmail[u.Email]; ok {
		return 0, fmt.Errorf("create user: %w", domain.ErrConflict)
	}
	f.nextID++
	cp := *u
	cp.ID = f.nextID
	f.byEmail[u.Email] = &cp
	return cp.ID, nil
}

func (f *fakeUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	u, ok := f.byEmail[strings.ToLower(email)]
	if !ok {
		return nil, fmt.Errorf("get user: %w", domain.ErrNotFound)
	}
	cp := *u
	return &cp, nil
}

type membership struct {
	teamID, userID int64
}

type fakeTeamRepo struct {
	teams   map[int64]*domain.Team
	members map[membership]domain.Role
	nextID  int64
}

func newFakeTeamRepo() *fakeTeamRepo {
	return &fakeTeamRepo{teams: map[int64]*domain.Team{}, members: map[membership]domain.Role{}}
}

func (f *fakeTeamRepo) CreateWithOwner(ctx context.Context, name string, ownerID int64) (int64, error) {
	f.nextID++
	f.teams[f.nextID] = &domain.Team{ID: f.nextID, Name: name, CreatedBy: ownerID}
	f.members[membership{f.nextID, ownerID}] = domain.RoleOwner
	return f.nextID, nil
}

func (f *fakeTeamRepo) ListByUser(ctx context.Context, userID int64) ([]domain.TeamWithRole, error) {
	var out []domain.TeamWithRole
	for m, role := range f.members {
		if m.userID == userID {
			out = append(out, domain.TeamWithRole{Team: *f.teams[m.teamID], Role: role})
		}
	}
	return out, nil
}

func (f *fakeTeamRepo) GetByID(ctx context.Context, teamID int64) (*domain.Team, error) {
	t, ok := f.teams[teamID]
	if !ok {
		return nil, fmt.Errorf("get team: %w", domain.ErrNotFound)
	}
	cp := *t
	return &cp, nil
}

func (f *fakeTeamRepo) RoleInTeam(ctx context.Context, teamID, userID int64) (domain.Role, error) {
	role, ok := f.members[membership{teamID, userID}]
	if !ok {
		return "", fmt.Errorf("role: %w", domain.ErrNotFound)
	}
	return role, nil
}

func (f *fakeTeamRepo) AddMember(ctx context.Context, teamID, userID int64, role domain.Role) error {
	key := membership{teamID, userID}
	if _, ok := f.members[key]; ok {
		return fmt.Errorf("add member: %w", domain.ErrConflict)
	}
	f.members[key] = role
	return nil
}

type fakeTaskRepo struct {
	tasks   map[int64]*domain.Task
	history map[int64][]domain.TaskHistory
	nextID  int64
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{tasks: map[int64]*domain.Task{}, history: map[int64][]domain.TaskHistory{}}
}

func (f *fakeTaskRepo) Create(ctx context.Context, t *domain.Task) (int64, error) {
	f.nextID++
	cp := *t
	cp.ID = f.nextID
	cp.CreatedAt = time.Now()
	f.tasks[cp.ID] = &cp
	return cp.ID, nil
}

func (f *fakeTaskRepo) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return nil, fmt.Errorf("get task: %w", domain.ErrNotFound)
	}
	cp := *t
	return &cp, nil
}

func (f *fakeTaskRepo) Update(ctx context.Context, t *domain.Task, history []domain.TaskHistory) error {
	cp := *t
	f.tasks[t.ID] = &cp
	f.history[t.ID] = append(f.history[t.ID], history...)
	return nil
}

func (f *fakeTaskRepo) List(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, int64, error) {
	var out []domain.Task
	for _, t := range f.tasks {
		if t.TeamID != filter.TeamID {
			continue
		}
		if filter.Status != nil && t.Status != *filter.Status {
			continue
		}
		if filter.AssigneeID != nil && (t.AssigneeID == nil || *t.AssigneeID != *filter.AssigneeID) {
			continue
		}
		out = append(out, *t)
	}
	return out, int64(len(out)), nil
}

func (f *fakeTaskRepo) History(ctx context.Context, taskID int64) ([]domain.TaskHistory, error) {
	return f.history[taskID], nil
}

type fakeCommentRepo struct {
	comments map[int64][]domain.TaskComment
	nextID   int64
}

func newFakeCommentRepo() *fakeCommentRepo {
	return &fakeCommentRepo{comments: map[int64][]domain.TaskComment{}}
}

func (f *fakeCommentRepo) Create(ctx context.Context, c *domain.TaskComment) (int64, error) {
	f.nextID++
	cp := *c
	cp.ID = f.nextID
	f.comments[c.TaskID] = append(f.comments[c.TaskID], cp)
	return cp.ID, nil
}

func (f *fakeCommentRepo) ListByTask(ctx context.Context, taskID int64, page, pageSize int) ([]domain.TaskComment, error) {
	return f.comments[taskID], nil
}

type fakeEmailSender struct {
	sent   int
	failed bool // если true — всегда ошибка
}

func (f *fakeEmailSender) SendInvite(ctx context.Context, to, teamName string) error {
	if f.failed {
		return fmt.Errorf("smtp is down")
	}
	f.sent++
	return nil
}
