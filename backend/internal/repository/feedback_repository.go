package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// feedbackRepository 使用原生 SQL 访问独立的用户意见反馈表。
type feedbackRepository struct {
	db *sql.DB
}

func NewFeedbackRepository(db *sql.DB) service.FeedbackRepository {
	return &feedbackRepository{db: db}
}

func (r *feedbackRepository) Create(ctx context.Context, item *service.FeedbackItem) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO user_feedback (user_id, category, content, contact)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at
	`, item.UserID, item.Category, item.Content, item.Contact).Scan(
		&item.ID, &item.Status, &item.CreatedAt,
	)
	return err
}

func (r *feedbackRepository) ListByUser(ctx context.Context, userID int64, limit int) ([]service.FeedbackItem, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, category, content, contact, status, created_at
		FROM user_feedback
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]service.FeedbackItem, 0)
	for rows.Next() {
		var item service.FeedbackItem
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.Category, &item.Content,
			&item.Contact, &item.Status, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListPublic 返回所有用户提交的反馈（按时间倒序），用户名一起带出供公开视图展示。
// 联系方式的脱敏由 service 层按浏览者身份处理。
func (r *feedbackRepository) ListPublic(ctx context.Context, limit int) ([]service.FeedbackItem, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT f.id, f.user_id, COALESCE(u.username, ''), f.category, f.content, f.contact, f.status, f.created_at
		FROM user_feedback f
		LEFT JOIN users u ON u.id = f.user_id
		ORDER BY f.created_at DESC, f.id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]service.FeedbackItem, 0)
	for rows.Next() {
		var item service.FeedbackItem
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.Username, &item.Category, &item.Content,
			&item.Contact, &item.Status, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// escapeFeedbackLike 转义 ILIKE 通配符，避免用户输入被当作模式匹配。
func escapeFeedbackLike(keyword string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + replacer.Replace(keyword) + "%"
}

func (r *feedbackRepository) AdminList(ctx context.Context, input service.FeedbackAdminListInput) ([]service.FeedbackItem, int64, error) {
	conditions := make([]string, 0, 3)
	args := make([]any, 0, 4)
	if input.Status != "" {
		args = append(args, input.Status)
		conditions = append(conditions, fmt.Sprintf("f.status = $%d", len(args)))
	}
	if input.Category != "" {
		args = append(args, input.Category)
		conditions = append(conditions, fmt.Sprintf("f.category = $%d", len(args)))
	}
	if input.Keyword != "" {
		args = append(args, escapeFeedbackLike(input.Keyword))
		conditions = append(conditions, fmt.Sprintf(
			"(f.content ILIKE $%d ESCAPE '\\' OR f.contact ILIKE $%d ESCAPE '\\' OR COALESCE(u.username, '') ILIKE $%d ESCAPE '\\')",
			len(args), len(args), len(args),
		))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}
	fromClause := "FROM user_feedback f LEFT JOIN users u ON u.id = f.user_id " + whereClause

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) "+fromClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := input.Page
	if page < 1 {
		page = 1
	}
	pageSize := input.PageSize
	if pageSize < 1 {
		pageSize = 50
	}
	limitArg := len(args) + 1
	offsetArg := len(args) + 2
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT f.id, f.user_id, COALESCE(u.username, ''), f.category, f.content, f.contact,
		       f.status, f.created_at, f.updated_at
		%s
		ORDER BY f.created_at DESC, f.id DESC
		LIMIT $%d OFFSET $%d
	`, fromClause, limitArg, offsetArg), queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]service.FeedbackItem, 0)
	for rows.Next() {
		var item service.FeedbackItem
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.Username, &item.Category, &item.Content,
			&item.Contact, &item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *feedbackRepository) UpdateStatus(ctx context.Context, id int64, status string) (bool, error) {
	var updatedID int64
	err := r.db.QueryRowContext(ctx, `
		UPDATE user_feedback
		SET status = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id
	`, status, id).Scan(&updatedID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
