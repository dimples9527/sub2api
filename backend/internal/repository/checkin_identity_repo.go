package repository

import (
	"context"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// ListUserIdentities 批量查询用户邮箱/用户名，供榜单脱敏展示（只读查询，不改用户表结构）。
func (r *checkInRepository) ListUserIdentities(ctx context.Context, userIDs []int64) (map[int64]service.CheckInUserIdentity, error) {
	result := make(map[int64]service.CheckInUserIdentity, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	placeholders := make([]string, len(userIDs))
	args := make([]any, len(userIDs))
	for i, id := range userIDs {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, COALESCE(email, ''), COALESCE(username, '')
		FROM users
		WHERE id IN (`+strings.Join(placeholders, ",")+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var email, username string
		if err := rows.Scan(&id, &email, &username); err != nil {
			return nil, err
		}
		result[id] = service.CheckInUserIdentity{Email: email, Username: username}
	}
	return result, rows.Err()
}
