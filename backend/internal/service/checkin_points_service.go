package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"
)

// ErrCheckInPointsInsufficient 表示积分余额不足以完成本次兑换。
var ErrCheckInPointsInsufficient = errors.New("积分不足")

// CheckInValidationError 表示兑换请求参数不符合当前配置（应返回 400 给用户）。
type CheckInValidationError struct {
	Message string
}

func (e *CheckInValidationError) Error() string { return e.Message }

// CheckInRedeemResult 是积分兑换余额的结果。
type CheckInRedeemResult struct {
	PointsDeducted int64   `json:"points_deducted"`
	AmountAdded    float64 `json:"amount_added"`
	PointsBalance  int64   `json:"points_balance"`
	Balance        float64 `json:"balance"`
}

func secureRandomInt63n(n int64) (int64, error) {
	if n <= 0 {
		return 0, errors.New("invalid random range")
	}
	value, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		return 0, err
	}
	return value.Int64(), nil
}

func checkInRandomHex(byteLen int) string {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}

// checkInPointsForDay 计算第 day 个连续签到日应发的积分：
// 命中档位日取档位固定积分；否则在每日随机区间 [min,max] 内均匀随机（含两端）。
func checkInPointsForDay(day int, cfg *CheckInConfig, rng func(int64) (int64, error)) (int64, error) {
	if cfg == nil {
		return 0, errors.New("签到配置为空")
	}
	for _, tier := range cfg.Tiers {
		if tier.Day == day {
			return tier.Points, nil
		}
	}
	minimum, maximum := cfg.DailyPointsMin, cfg.DailyPointsMax
	if maximum <= minimum {
		return minimum, nil
	}
	if rng == nil {
		rng = secureRandomInt63n
	}
	offset, err := rng(maximum - minimum + 1)
	if err != nil {
		return 0, err
	}
	return minimum + offset, nil
}

// RedeemPoints 将积分按后台配置比例兑换为账户余额（事务内扣积分 + 加余额 + 写流水 + 审计）。
func (s *CheckInService) RedeemPoints(ctx context.Context, userID int64, points int64) (*CheckInRedeemResult, error) {
	cfg, err := s.GetCheckInConfig(ctx)
	if err != nil {
		return nil, err
	}
	if points <= 0 {
		return nil, &CheckInValidationError{Message: "兑换积分必须大于 0"}
	}
	if points < cfg.Exchange.MinRedeemPoints {
		return nil, &CheckInValidationError{Message: fmt.Sprintf("最低兑换 %d 积分", cfg.Exchange.MinRedeemPoints)}
	}
	if cfg.Exchange.StepPoints > 0 && points%cfg.Exchange.StepPoints != 0 {
		return nil, &CheckInValidationError{Message: fmt.Sprintf("兑换积分需为 %d 的整数倍", cfg.Exchange.StepPoints)}
	}
	if points > 100000000 {
		return nil, &CheckInValidationError{Message: "单次兑换积分过大"}
	}

	ref := fmt.Sprintf("rdm_%d_%s", time.Now().UnixMilli(), checkInRandomHex(4))
	pointsBalance, amountAdded, balance, err := s.repo.RedeemPoints(ctx, userID, points, cfg.Exchange.PointsPerUnit, ref)
	if err != nil {
		return nil, err
	}
	s.recordPointsRedeemAudit(userID, points, amountAdded, ref)
	return &CheckInRedeemResult{
		PointsDeducted: points,
		AmountAdded:    amountAdded,
		PointsBalance:  pointsBalance,
		Balance:        balance,
	}, nil
}

func (s *CheckInService) recordPointsRedeemAudit(userID int64, points int64, amount float64, ref string) {
	if s.audit == nil {
		return
	}
	actorID := userID
	s.audit.Record(&AuditLog{
		ActorUserID: &actorID,
		ActorEmail:  formatCheckInUserName(userID),
		ActorRole:   "user",
		AuthMethod:  AuditAuthMethodJWT,
		Action:      "user.points_redeem",
		Method:      "POST",
		Path:        "/api/v1/check-in/points/redeem",
		StatusCode:  200,
		Extra: map[string]any{
			"points": points,
			"amount": amount,
			"ref":    ref,
		},
	})
}

// GetPointsLedger 返回用户的积分流水明细及三项汇总。
// page 从 1 开始，pageSize 限制在 1–100，默认 20。
func (s *CheckInService) GetPointsLedger(ctx context.Context, userID int64, page, pageSize int) (*CheckInPointsLedger, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	items, total, err := s.repo.ListPointsLedger(ctx, userID, offset, pageSize)
	if err != nil {
		return nil, err
	}
	balance, earned, redeemed, err := s.repo.PointsLedgerSummary(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CheckInPointsLedgerEntry{}
	}
	return &CheckInPointsLedger{
		Items:          items,
		Total:          total,
		Page:           page,
		PageSize:       pageSize,
		PointsBalance:  balance,
		PointsEarned:   earned,
		PointsRedeemed: redeemed,
	}, nil
}
