package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	driver "github.com/go-sql-driver/mysql"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type TeamRepo struct {
	db *sql.DB
}

func NewTeamRepo(db *sql.DB) *TeamRepo {
	return &TeamRepo{db: db}
}

// CreateWithOwner создает команду и членство owner одной транзакцией
func (r *TeamRepo) CreateWithOwner(ctx context.Context, name string, ownerID int64) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("create team: begin tx: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `INSERT INTO teams (name, created_by) VALUES (?, ?)`, name, ownerID)
	if err != nil {
		return 0, fmt.Errorf("create team: %w", err)
	}
	teamID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create team: last insert id: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, 'owner')`, teamID, ownerID)
	if err != nil {
		return 0, fmt.Errorf("create team: add owner: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("create team: commit: %w", err)
	}
	return teamID, nil
}

func (r *TeamRepo) ListByUser(ctx context.Context, userID int64) ([]domain.TeamWithRole, error) {
	const query = `
		SELECT t.id, t.name, t.created_by, t.created_at, t.updated_at, tm.role
		FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = ?
		ORDER BY t.id`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	defer rows.Close()

	var teams []domain.TeamWithRole
	for rows.Next() {
		var t domain.TeamWithRole
		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt, &t.Role); err != nil {
			return nil, fmt.Errorf("list teams: scan: %w", err)
		}
		teams = append(teams, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	return teams, nil
}

func (r *TeamRepo) GetByID(ctx context.Context, teamID int64) (*domain.Team, error) {
	const query = `SELECT id, name, created_by, created_at, updated_at FROM teams WHERE id = ?`

	var t domain.Team
	err := r.db.QueryRowContext(ctx, query, teamID).
		Scan(&t.ID, &t.Name, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get team: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("get team: %w", err)
	}
	return &t, nil
}

// RoleInTeam возвращает роль пользователя в команде, ErrNotFound если он не член
func (r *TeamRepo) RoleInTeam(ctx context.Context, teamID, userID int64) (domain.Role, error) {
	const query = `SELECT role FROM team_members WHERE team_id = ? AND user_id = ?`

	var role domain.Role
	err := r.db.QueryRowContext(ctx, query, teamID, userID).Scan(&role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("role in team: %w", domain.ErrNotFound)
		}
		return "", fmt.Errorf("role in team: %w", err)
	}
	return role, nil
}

func (r *TeamRepo) AddMember(ctx context.Context, teamID, userID int64, role domain.Role) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, ?)`, teamID, userID, role)
	if err != nil {
		var mysqlErr *driver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return fmt.Errorf("add member: %w", domain.ErrConflict)
		}
		return fmt.Errorf("add member: %w", err)
	}
	return nil
}
