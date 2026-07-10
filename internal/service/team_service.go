package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/email"
)

type TeamService struct {
	teams TeamRepository
	users UserRepository
	email email.Sender
}

func NewTeamService(teams TeamRepository, users UserRepository, sender email.Sender) *TeamService {
	return &TeamService{teams: teams, users: users, email: sender}
}

func (s *TeamService) Create(ctx context.Context, userID int64, name string) (*domain.Team, error) {
	id, err := s.teams.CreateWithOwner(ctx, name, userID)
	if err != nil {
		return nil, fmt.Errorf("create team: %w", err)
	}
	team, err := s.teams.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("create team: %w", err)
	}
	return team, nil
}

func (s *TeamService) ListMine(ctx context.Context, userID int64) ([]domain.TeamWithRole, error) {
	return s.teams.ListByUser(ctx, userID)
}

// Invite: только owner/admin, выдать admin может только owner
func (s *TeamService) Invite(ctx context.Context, inviterID, teamID int64, inviteeEmail string, role domain.Role) error {
	inviterRole, err := s.teams.RoleInTeam(ctx, teamID, inviterID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return fmt.Errorf("invite: %w", domain.ErrForbidden)
		}
		return fmt.Errorf("invite: %w", err)
	}
	if !inviterRole.AtLeast(domain.RoleAdmin) {
		return fmt.Errorf("invite: %w", domain.ErrForbidden)
	}
	if role == "" {
		role = domain.RoleMember
	}
	if role == domain.RoleAdmin && inviterRole != domain.RoleOwner {
		return fmt.Errorf("invite: only owner can grant admin: %w", domain.ErrForbidden)
	}
	if role == domain.RoleOwner {
		return fmt.Errorf("invite: cannot grant owner: %w", domain.ErrInvalidInput)
	}

	invitee, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(inviteeEmail)))
	if err != nil {
		return fmt.Errorf("invite: %w", err)
	}

	if err := s.teams.AddMember(ctx, teamID, invitee.ID, role); err != nil {
		return fmt.Errorf("invite: %w", err)
	}

	// письмо после успешной записи, best effort: сбой почты не отменяет приглашение
	team, err := s.teams.GetByID(ctx, teamID)
	teamName := ""
	if err == nil {
		teamName = team.Name
	}
	if err := s.email.SendInvite(ctx, invitee.Email, teamName); err != nil {
		log.Printf("invite: email failed: %v", err)
	}
	return nil
}
