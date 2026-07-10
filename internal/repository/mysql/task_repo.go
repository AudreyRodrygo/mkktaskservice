package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type TaskRepo struct {
	db *sql.DB
}

func NewTaskRepo(db *sql.DB) *TaskRepo {
	return &TaskRepo{db: db}
}

func (r *TaskRepo) Create(ctx context.Context, t *domain.Task) (int64, error) {
	const query = `
		INSERT INTO tasks (team_id, created_by, assignee_id, title, description, status, priority)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(ctx, query,
		t.TeamID, t.CreatedBy, t.AssigneeID, t.Title, t.Description, t.Status, t.Priority)
	if err != nil {
		return 0, fmt.Errorf("create task: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create task: last insert id: %w", err)
	}
	return id, nil
}

func (r *TaskRepo) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	const query = `
		SELECT id, team_id, created_by, assignee_id, title, description,
		       status, priority, completed_at, created_at, updated_at
		FROM tasks WHERE id = ?`

	var t domain.Task
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID, &t.TeamID, &t.CreatedBy, &t.AssigneeID, &t.Title, &t.Description,
		&t.Status, &t.Priority, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get task: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("get task: %w", err)
	}
	return &t, nil
}

// Update пишет задачу и строки истории одной транзакцией
func (r *TaskRepo) Update(ctx context.Context, t *domain.Task, history []domain.TaskHistory) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("update task: begin tx: %w", err)
	}
	defer tx.Rollback()

	const query = `
		UPDATE tasks
		SET title = ?, description = ?, status = ?, priority = ?, assignee_id = ?, completed_at = ?
		WHERE id = ?`

	_, err = tx.ExecContext(ctx, query,
		t.Title, t.Description, t.Status, t.Priority, t.AssigneeID, t.CompletedAt, t.ID)
	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}

	for _, h := range history {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO task_history (task_id, changed_by, field_changed, old_value, new_value)
			 VALUES (?, ?, ?, ?, ?)`,
			h.TaskID, h.ChangedBy, h.FieldChanged, h.OldValue, h.NewValue)
		if err != nil {
			return fmt.Errorf("update task: history: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("update task: commit: %w", err)
	}
	return nil
}

// List — фильтрация и пагинация на уровне БД
func (r *TaskRepo) List(ctx context.Context, f domain.TaskFilter) ([]domain.Task, int64, error) {
	where := []string{"team_id = ?"}
	args := []any{f.TeamID}

	if f.Status != nil {
		where = append(where, "status = ?")
		args = append(args, *f.Status)
	}
	if f.AssigneeID != nil {
		where = append(where, "assignee_id = ?")
		args = append(args, *f.AssigneeID)
	}
	cond := strings.Join(where, " AND ")

	var total int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks WHERE `+cond, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("list tasks: count: %w", err)
	}

	query := `
		SELECT id, team_id, created_by, assignee_id, title, description,
		       status, priority, completed_at, created_at, updated_at
		FROM tasks WHERE ` + cond + `
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?`
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(
			&t.ID, &t.TeamID, &t.CreatedBy, &t.AssigneeID, &t.Title, &t.Description,
			&t.Status, &t.Priority, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("list tasks: scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, total, nil
}

func (r *TaskRepo) History(ctx context.Context, taskID int64) ([]domain.TaskHistory, error) {
	const query = `
		SELECT id, task_id, changed_by, field_changed, old_value, new_value, changed_at
		FROM task_history
		WHERE task_id = ?
		ORDER BY changed_at, id`

	rows, err := r.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("task history: %w", err)
	}
	defer rows.Close()

	var items []domain.TaskHistory
	for rows.Next() {
		var h domain.TaskHistory
		if err := rows.Scan(&h.ID, &h.TaskID, &h.ChangedBy, &h.FieldChanged, &h.OldValue, &h.NewValue, &h.ChangedAt); err != nil {
			return nil, fmt.Errorf("task history: scan: %w", err)
		}
		items = append(items, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("task history: %w", err)
	}
	return items, nil
}
