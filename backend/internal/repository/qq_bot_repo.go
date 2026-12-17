package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/lib/pq"
)

// qqBotCheckInRepository 使用原生 SQL 访问 QQ 群签到相关的两张业务表与 users.balance，
// 不为单一业务表改动共享 ent schema。
type qqBotCheckInRepository struct {
	db *sql.DB
}

// NewQQBotCheckInRepository 创建 QQ 群签到仓储。
func NewQQBotCheckInRepository(db *sql.DB) service.QQBotCheckInRepository {
	return &qqBotCheckInRepository{db: db}
}

func (r *qqBotCheckInRepository) GetBindingByUser(ctx context.Context, platform string, userID int64) (*service.QQBotBinding, error) {
	return r.getBinding(ctx, `WHERE platform = $1 AND user_id = $2`, platform, userID)
}

func (r *qqBotCheckInRepository) GetBindingByOpenID(ctx context.Context, platform, openID string) (*service.QQBotBinding, error) {
	return r.getBinding(ctx, `WHERE platform = $1 AND openid = $2`, platform, openID)
}

func (r *qqBotCheckInRepository) getBinding(ctx context.Context, where string, args ...any) (*service.QQBotBinding, error) {
	var binding service.QQBotBinding
	err := r.db.QueryRowContext(ctx, `
		SELECT platform, openid, user_id, bound_group_openid, created_at, updated_at
		FROM checkin_qq_bindings
		`+where+`
		LIMIT 1
	`, args...).Scan(
		&binding.Platform,
		&binding.OpenID,
		&binding.UserID,
		&binding.BoundGroupOpenID,
		&binding.CreatedAt,
		&binding.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

func (r *qqBotCheckInRepository) DeleteBindingByUser(ctx context.Context, platform string, userID int64) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM checkin_qq_bindings
		WHERE platform = $1 AND user_id = $2
	`, platform, userID)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// BindByCode 在单个事务内消费绑定码并写入（覆盖）一对一绑定关系。
// 绑定码不存在/已用/过期时返回 (0, false, nil)。
func (r *qqBotCheckInRepository) BindByCode(ctx context.Context, platform, code, openID, groupOpenID string, now time.Time) (int64, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback()

	var codeID, userID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id
		FROM checkin_qq_bind_codes
		WHERE code = $1 AND used_at IS NULL AND expires_at > $2
		FOR UPDATE
	`, code, now).Scan(&codeID, &userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM checkin_qq_bindings
		WHERE platform = $1 AND (openid = $2 OR user_id = $3)
	`, platform, openID, userID); err != nil {
		return 0, false, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_qq_bindings (platform, openid, user_id, bound_group_openid, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
	`, platform, openID, userID, groupOpenID, now); err != nil {
		if isQQBotUniqueViolation(err) {
			return 0, false, service.ErrQQBotBindConflict
		}
		return 0, false, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE checkin_qq_bind_codes
		SET used_at = $1
		WHERE id = $2
	`, now, codeID); err != nil {
		return 0, false, err
	}

	if err := tx.Commit(); err != nil {
		return 0, false, err
	}
	return userID, true, nil
}

// CreateBindCode 使该用户旧的未使用绑定码失效，清理已过期未使用码，再写入新码。
func (r *qqBotCheckInRepository) CreateBindCode(ctx context.Context, userID int64, code string, now, expiresAt time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE checkin_qq_bind_codes
		SET used_at = $1
		WHERE user_id = $2 AND used_at IS NULL
	`, now, userID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM checkin_qq_bind_codes
		WHERE used_at IS NULL AND expires_at < $1
	`, now); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_qq_bind_codes (user_id, code, expires_at, created_at)
		VALUES ($1, $2, $3, $4)
	`, userID, code, expiresAt, now); err != nil {
		if isQQBotUniqueViolation(err) {
			return service.ErrQQBotBindCodeCollision
		}
		return err
	}

	return tx.Commit()
}

func (r *qqBotCheckInRepository) GetUserBalance(ctx context.Context, userID int64) (float64, error) {
	var balance float64
	err := r.db.QueryRowContext(ctx, `
		SELECT balance::double precision
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
		LIMIT 1
	`, userID).Scan(&balance)
	if err != nil {
		return 0, err
	}
	return balance, nil
}

// GetUserIdentity 读取账号邮箱/用户名用于群回复前缀展示（只读，不改用户表结构）。
func (r *qqBotCheckInRepository) GetUserIdentity(ctx context.Context, userID int64) (service.CheckInUserIdentity, error) {
	var identity service.CheckInUserIdentity
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(email, ''), COALESCE(username, '')
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
		LIMIT 1
	`, userID).Scan(&identity.Email, &identity.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return service.CheckInUserIdentity{}, nil
	}
	if err != nil {
		return service.CheckInUserIdentity{}, err
	}
	return identity, nil
}

func isQQBotUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
