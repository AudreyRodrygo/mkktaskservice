package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

type CommentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) Create(ctx context.Context, c *domain.TaskComment) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO task_comments (task_id, user_id, content) VALUES (?, ?, ?)`,
		c.TaskID, c.UserID, c.Content)
	if err != nil {
		return 0, fmt.Errorf("create comment: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create comment: last insert id: %w", err)
	}
	return id, nil
}

func (r *CommentRepo) ListByTask(ctx context.Context, taskID int64, page, pageSize int) ([]domain.TaskComment, error) {
	const query = `
		SELECT id, task_id, user_id, content, created_at, updated_at
		FROM task_comments
		WHERE task_id = ?
		ORDER BY created_at, id
		LIMIT ? OFFSET ?`

	rows, err := r.db.QueryContext(ctx, query, taskID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	defer rows.Close()

	var comments []domain.TaskComment
	for rows.Next() {
		var c domain.TaskComment
		if err := rows.Scan(&c.ID, &c.TaskID, &c.UserID, &c.Content, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("list comments: scan: %w", err)
		}
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	return comments, nil
}
