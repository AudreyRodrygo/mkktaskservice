package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type StatsRepo struct {
	db *sql.DB
}

func NewStatsRepo(db *sql.DB) *StatsRepo {
	return &StatsRepo{db: db}
}

// а) JOIN 3 таблиц + агрегация: команда, участники, done за 7 дней.
// Дата в CASE, а не в WHERE — иначе LEFT JOIN потеряет команды без задач.
// COUNT(DISTINCT ...) — против задвоения из-за перемножения JOIN.
func (r *StatsRepo) TeamSummary(ctx context.Context, userID int64) ([]domain.TeamSummary, error) {
	const query = `
		SELECT
			t.id,
			t.name,
			COUNT(DISTINCT tm.user_id) AS members,
			COUNT(DISTINCT CASE
				WHEN tk.status = 'done' AND tk.completed_at >= NOW() - INTERVAL 7 DAY
				THEN tk.id
			END) AS done_last_7_days
		FROM teams t
		LEFT JOIN team_members tm ON tm.team_id = t.id
		LEFT JOIN tasks tk ON tk.team_id = t.id
		WHERE t.id IN (SELECT team_id FROM team_members WHERE user_id = ?)
		GROUP BY t.id, t.name
		ORDER BY t.id`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("team summary: %w", err)
	}
	defer rows.Close()

	var items []domain.TeamSummary
	for rows.Next() {
		var s domain.TeamSummary
		if err := rows.Scan(&s.TeamID, &s.TeamName, &s.Members, &s.DoneLast7Days); err != nil {
			return nil, fmt.Errorf("team summary: scan: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("team summary: %w", err)
	}
	return items, nil
}

// б) CTE + оконная функция: топ-3 автора задач в каждой команде за месяц.
// ROW_NUMBER считается после GROUP BY, tie-breaker по user_id для стабильного порядка.
func (r *StatsRepo) TopCreators(ctx context.Context, userID int64) ([]domain.TopCreator, error) {
	const query = `
		WITH counts AS (
			SELECT team_id, created_by, COUNT(*) AS cnt
			FROM tasks
			WHERE created_at >= NOW() - INTERVAL 1 MONTH
			  AND team_id IN (SELECT team_id FROM team_members WHERE user_id = ?)
			GROUP BY team_id, created_by
		),
		ranked AS (
			SELECT
				c.*,
				ROW_NUMBER() OVER (PARTITION BY c.team_id ORDER BY c.cnt DESC, c.created_by ASC) AS rn
			FROM counts c
		)
		SELECT r.team_id, t.name, r.created_by, u.name, r.cnt, r.rn
		FROM ranked r
		JOIN teams t ON t.id = r.team_id
		JOIN users u ON u.id = r.created_by
		WHERE r.rn <= 3
		ORDER BY r.team_id, r.rn`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("top creators: %w", err)
	}
	defer rows.Close()

	var items []domain.TopCreator
	for rows.Next() {
		var c domain.TopCreator
		if err := rows.Scan(&c.TeamID, &c.TeamName, &c.UserID, &c.UserName, &c.TasksCreated, &c.Rank); err != nil {
			return nil, fmt.Errorf("top creators: scan: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("top creators: %w", err)
	}
	return items, nil
}

// в) анти-джойн: задачи, где исполнитель не член команды задачи.
// NOT EXISTS вместо NOT IN — NOT IN ломается на NULL.
func (r *StatsRepo) InvalidAssignees(ctx context.Context, userID int64) ([]domain.InvalidAssignee, error) {
	const query = `
		SELECT tk.id, tk.title, tk.team_id, tk.assignee_id
		FROM tasks tk
		WHERE tk.assignee_id IS NOT NULL
		  AND tk.team_id IN (SELECT team_id FROM team_members WHERE user_id = ?)
		  AND NOT EXISTS (
			SELECT 1
			FROM team_members tm
			WHERE tm.team_id = tk.team_id AND tm.user_id = tk.assignee_id
		  )
		ORDER BY tk.id`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("invalid assignees: %w", err)
	}
	defer rows.Close()

	var items []domain.InvalidAssignee
	for rows.Next() {
		var v domain.InvalidAssignee
		if err := rows.Scan(&v.TaskID, &v.Title, &v.TeamID, &v.AssigneeID); err != nil {
			return nil, fmt.Errorf("invalid assignees: scan: %w", err)
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("invalid assignees: %w", err)
	}
	return items, nil
}
