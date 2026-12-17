package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

var (
	// ErrQQBotBindCodeCollision 表示生成的绑定码与当前活跃绑定码碰撞（内部重试）。
	ErrQQBotBindCodeCollision = errors.New("qq bot bind code collision")
	// ErrQQBotBindConflict 表示绑定写入时违反一对一唯一约束（并发竞争）。
	ErrQQBotBindConflict = errors.New("qq bot binding conflict")
	// ErrQQBotDisabled 表示 QQ 机器人签到功能未开启。
	ErrQQBotDisabled = errors.New("qq bot check-in is disabled")
	// ErrQQBotInvalidToken 表示回调请求的 X-Bot-Token 缺失或错误。
	ErrQQBotInvalidToken = errors.New("invalid qq bot token")
	// ErrQQBotGroupNotAllowed 表示群不在白名单内（含白名单为空时的 fail-closed）。
	ErrQQBotGroupNotAllowed = errors.New("qq group not allowed")
)

const (
	qqBotBindCodeRetries   = 5
	qqBotEventDedupeWindow = 60 * time.Second
	qqBotRateWindow        = time.Minute
	qqBotLimiterMaxEntries = 4096
)

// 机器人回复文案（群内中文，金额沿用签到页 $x.xx 格式）。
const (
	qqBotDefaultBindPrefix   = "绑定"
	qqBotBindSuccessReply    = "绑定成功！之后在群里发送「签到」即可自动签到"
	qqBotBindConflictReply   = "绑定失败，请稍后重试"
	qqBotUnbindNotFoundReply = "当前 QQ 尚未绑定账号"
	qqBotUnbindSuccessReply  = "已解绑，之后不再自动签到"
)

// qqBotBindPrefixFor 取后台配置的绑定前缀（空则回退默认「绑定」）。
func qqBotBindPrefixFor(cfg *QQBotCheckInConfig) string {
	if cfg != nil {
		if prefix := normalizeQQBotTriggerWord(cfg.Triggers.BindPrefix); prefix != "" {
			return prefix
		}
	}
	return qqBotDefaultBindPrefix
}

func qqBotBindExample(prefix string) string {
	return fmt.Sprintf("「%s 你的6位绑定码」（例如：%s 123456）", prefix, prefix)
}

func formatQQBotBindGuide(prefix string) string {
	return "该 QQ 尚未绑定账号。绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送" + qqBotBindExample(prefix) + "。"
}

func formatQQBotBindUsage(prefix string) string {
	return "绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送" + qqBotBindExample(prefix) + "。"
}

func formatQQBotBindInvalid(prefix string) string {
	return "绑定码无效或已过期，请到 sub2api 签到中心 →「QQ 群签到」重新生成绑定码，再在本群发送" + qqBotBindExample(prefix) + "。"
}

// QQBotBinding 是 QQ openid 与 sub2api 用户的一对一绑定关系。
type QQBotBinding struct {
	Platform         string
	OpenID           string
	UserID           int64
	BoundGroupOpenID string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// QQBotBindCode 是用户端生成的一次性绑定码。
type QQBotBindCode struct {
	Code      string
	ExpiresAt time.Time
}

// QQBotEvent 是机器人回调接口的公共身份字段（不包含 user_id，身份只能由 openid 映射）。
type QQBotEvent struct {
	EventID     string `json:"event_id"`
	OpenID      string `json:"openid"`
	GroupOpenID string `json:"group_openid"`
}

// QQBotCheckInRepository 抽象 QQ 群签到相关的持久化操作。
type QQBotCheckInRepository interface {
	GetBindingByUser(ctx context.Context, platform string, userID int64) (*QQBotBinding, error)
	GetBindingByOpenID(ctx context.Context, platform, openID string) (*QQBotBinding, error)
	DeleteBindingByUser(ctx context.Context, platform string, userID int64) (bool, error)
	BindByCode(ctx context.Context, platform, code, openID, groupOpenID string, now time.Time) (int64, bool, error)
	CreateBindCode(ctx context.Context, userID int64, code string, now, expiresAt time.Time) error
	GetUserBalance(ctx context.Context, userID int64) (float64, error)
	// GetUserIdentity 返回绑定账号的邮箱/用户名，用于群回复前缀展示。
	GetUserIdentity(ctx context.Context, userID int64) (CheckInUserIdentity, error)
}

// QQBotCheckInService 处理 QQ 官方机器人签到、余额查询、绑定与访问控制。
type QQBotCheckInService struct {
	repo         QQBotCheckInRepository
	checkIn      *CheckInService
	settings     SettingRepository
	audit        *AuditLogService
	now          func() time.Time
	mu           sync.Mutex
	seenEvents   map[string]time.Time
	lastByUser   map[string]time.Time
	recentByUser map[string][]time.Time
}

// NewQQBotCheckInService 创建 QQ 群签到服务。
func NewQQBotCheckInService(
	repo QQBotCheckInRepository,
	checkIn *CheckInService,
	settings SettingRepository,
	audit *AuditLogService,
) *QQBotCheckInService {
	return &QQBotCheckInService{
		repo:         repo,
		checkIn:      checkIn,
		settings:     settings,
		audit:        audit,
		now:          time.Now,
		seenEvents:   make(map[string]time.Time),
		lastByUser:   make(map[string]time.Time),
		recentByUser: make(map[string][]time.Time),
	}
}

// Authorize 校验机器人调用令牌、功能开关与群白名单。
// 任一不通过都拒绝，且白名单为空时一律拒绝（fail-closed）。
func (s *QQBotCheckInService) Authorize(ctx context.Context, token, groupOpenID string) error {
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return err
	}
	// 先校验令牌，避免未认证请求探测功能开关状态。
	if cfg.BotToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(cfg.BotToken)) != 1 {
		return ErrQQBotInvalidToken
	}
	if !cfg.Enabled {
		return ErrQQBotDisabled
	}
	if !qqBotGroupAllowed(cfg, groupOpenID) {
		return ErrQQBotGroupNotAllowed
	}
	return nil
}

// GetBotCommands 供网关拉取触发词配置：仅校验共享令牌，不要求功能启用或群白名单。
func (s *QQBotCheckInService) GetBotCommands(ctx context.Context, token string) (*QQBotTriggerWords, error) {
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	if cfg.BotToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(cfg.BotToken)) != 1 {
		return nil, ErrQQBotInvalidToken
	}
	triggers := cloneQQBotTriggerWords(cfg.Triggers)
	return &triggers, nil
}

func qqBotGroupAllowed(cfg *QQBotCheckInConfig, groupOpenID string) bool {
	groupOpenID = strings.TrimSpace(groupOpenID)
	if groupOpenID == "" {
		return false
	}
	for _, allowed := range cfg.GroupWhitelist {
		if allowed == groupOpenID {
			return true
		}
	}
	return false
}

func normalizeQQBotEvent(ev QQBotEvent) QQBotEvent {
	return QQBotEvent{
		EventID:     strings.TrimSpace(ev.EventID),
		OpenID:      strings.TrimSpace(ev.OpenID),
		GroupOpenID: strings.TrimSpace(ev.GroupOpenID),
	}
}

// allowEvent 执行按 event_id 去重、按 openid 冷却与每分钟配额限流。
// 超限或重复返回 false（调用方直接返回空 reply，不触达业务表）。
func (s *QQBotCheckInService) allowEvent(cfg *QQBotCheckInConfig, ev QQBotEvent) bool {
	if ev.OpenID == "" {
		return false
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLimiterLocked(now)

	if ev.EventID != "" {
		if seenAt, ok := s.seenEvents[ev.EventID]; ok && now.Sub(seenAt) < qqBotEventDedupeWindow {
			return false
		}
	}
	if cfg.CooldownSeconds > 0 {
		if last, ok := s.lastByUser[ev.OpenID]; ok && now.Sub(last) < time.Duration(cfg.CooldownSeconds)*time.Second {
			return false
		}
	}

	cutoff := now.Add(-qqBotRateWindow)
	window := s.recentByUser[ev.OpenID]
	kept := window[:0]
	for _, ts := range window {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if cfg.MaxRequestsPerMinute <= 0 || len(kept) >= cfg.MaxRequestsPerMinute {
		s.recentByUser[ev.OpenID] = kept
		return false
	}
	kept = append(kept, now)
	s.recentByUser[ev.OpenID] = kept
	if ev.EventID != "" {
		s.seenEvents[ev.EventID] = now
	}
	s.lastByUser[ev.OpenID] = now
	return true
}

func (s *QQBotCheckInService) pruneLimiterLocked(now time.Time) {
	if len(s.seenEvents)+len(s.recentByUser)+len(s.lastByUser) <= qqBotLimiterMaxEntries {
		return
	}
	for id, ts := range s.seenEvents {
		if now.Sub(ts) > qqBotEventDedupeWindow {
			delete(s.seenEvents, id)
		}
	}
	for id, ts := range s.lastByUser {
		if now.Sub(ts) > 5*qqBotRateWindow {
			delete(s.lastByUser, id)
		}
	}
	cutoff := now.Add(-qqBotRateWindow)
	for id, window := range s.recentByUser {
		kept := window[:0]
		for _, ts := range window {
			if ts.After(cutoff) {
				kept = append(kept, ts)
			}
		}
		if len(kept) == 0 {
			delete(s.recentByUser, id)
		} else {
			s.recentByUser[id] = kept
		}
	}
}

// CreateBindCode 为当前登录用户生成 6 位一次性绑定码（使旧码失效）。
func (s *QQBotCheckInService) CreateBindCode(ctx context.Context, userID int64) (*QQBotBindCode, error) {
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	ttl := time.Duration(cfg.BindCodeTTLMinutes) * time.Minute
	now := s.now()
	for attempt := 0; attempt < qqBotBindCodeRetries; attempt++ {
		code, err := generateQQBotBindCode()
		if err != nil {
			return nil, err
		}
		expiresAt := now.Add(ttl)
		err = s.repo.CreateBindCode(ctx, userID, code, now, expiresAt)
		if errors.Is(err, ErrQQBotBindCodeCollision) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return &QQBotBindCode{Code: code, ExpiresAt: expiresAt}, nil
	}
	return nil, errors.New("生成绑定码失败，请稍后重试")
}

func generateQQBotBindCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// GetBinding 返回当前用户已绑定的 QQ 关系；未绑定返回 (nil, nil)。
func (s *QQBotCheckInService) GetBinding(ctx context.Context, userID int64) (*QQBotBinding, error) {
	return s.repo.GetBindingByUser(ctx, QQBotPlatformOfficial, userID)
}

// UnbindByUser 解除当前登录用户的 QQ 绑定（幂等）。
func (s *QQBotCheckInService) UnbindByUser(ctx context.Context, userID int64) (bool, error) {
	binding, err := s.repo.GetBindingByUser(ctx, QQBotPlatformOfficial, userID)
	if err != nil {
		return false, err
	}
	if binding == nil {
		return false, nil
	}
	deleted, err := s.repo.DeleteBindingByUser(ctx, QQBotPlatformOfficial, userID)
	if err != nil {
		return false, err
	}
	if deleted {
		s.recordAudit(userID, "user.qq_unbind", QQBotEvent{OpenID: binding.OpenID, GroupOpenID: binding.BoundGroupOpenID})
	}
	return deleted, nil
}

// HandleBind 处理群内「绑定 <6位码>」：消费绑定码并建立一对一绑定。
func (s *QQBotCheckInService) HandleBind(ctx context.Context, event QQBotEvent, code string) (string, error) {
	ev := normalizeQQBotEvent(event)
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return "", err
	}
	if !s.allowEvent(cfg, ev) {
		return "", nil
	}
	code = strings.TrimSpace(code)
	bindPrefix := qqBotBindPrefixFor(cfg)
	if !isQQBotBindCode(code) {
		return formatQQBotBindUsage(bindPrefix), nil
	}
	userID, ok, err := s.repo.BindByCode(ctx, QQBotPlatformOfficial, code, ev.OpenID, ev.GroupOpenID, s.now())
	if err != nil {
		if errors.Is(err, ErrQQBotBindConflict) {
			return qqBotBindConflictReply, nil
		}
		return "", err
	}
	if !ok {
		return formatQQBotBindInvalid(bindPrefix), nil
	}
	s.recordAudit(userID, "user.qq_bind", ev)
	return s.replyPrefix(ctx, userID) + qqBotBindSuccessReply, nil
}

// HandleCheckIn 处理群内「签到」：为绑定账号执行当日签到并复用现有发奖/防重逻辑。
func (s *QQBotCheckInService) HandleCheckIn(ctx context.Context, event QQBotEvent) (string, error) {
	ev := normalizeQQBotEvent(event)
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return "", err
	}
	if !s.allowEvent(cfg, ev) {
		return "", nil
	}
	binding, err := s.repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, ev.OpenID)
	if err != nil {
		return "", err
	}
	if binding == nil {
		return formatQQBotBindGuide(qqBotBindPrefixFor(cfg)), nil
	}
	prefix := s.replyPrefix(ctx, binding.UserID)
	status, points, err := s.checkIn.CheckInByBot(ctx, binding.UserID, ev.OpenID, ev.GroupOpenID)
	if errors.Is(err, ErrAlreadyCheckedIn) {
		status, err = s.checkIn.GetStatus(ctx, binding.UserID)
		if err != nil {
			return "", err
		}
		return prefix + formatQQBotAlreadyCheckedIn(status), nil
	}
	if err != nil {
		return "", err
	}
	return prefix + formatQQBotCheckInSuccess(status, points), nil
}

// HandleStatus 处理群内「查询 / 我的签到」：返回签到状态摘要与余额。
func (s *QQBotCheckInService) HandleStatus(ctx context.Context, event QQBotEvent) (string, error) {
	ev := normalizeQQBotEvent(event)
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return "", err
	}
	if !s.allowEvent(cfg, ev) {
		return "", nil
	}
	binding, err := s.repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, ev.OpenID)
	if err != nil {
		return "", err
	}
	if binding == nil {
		return formatQQBotBindGuide(qqBotBindPrefixFor(cfg)), nil
	}
	status, err := s.checkIn.GetStatus(ctx, binding.UserID)
	if err != nil {
		return "", err
	}
	balance, err := s.repo.GetUserBalance(ctx, binding.UserID)
	if err != nil {
		return "", err
	}
	return s.replyPrefix(ctx, binding.UserID) + formatQQBotStatus(status, balance), nil
}

// HandleBalance 处理群内「余额 / 查询余额」：严格只读，仅返回绑定账号的余额文案。
func (s *QQBotCheckInService) HandleBalance(ctx context.Context, event QQBotEvent) (string, error) {
	ev := normalizeQQBotEvent(event)
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return "", err
	}
	if !s.allowEvent(cfg, ev) {
		return "", nil
	}
	binding, err := s.repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, ev.OpenID)
	if err != nil {
		return "", err
	}
	if binding == nil {
		return formatQQBotBindGuide(qqBotBindPrefixFor(cfg)), nil
	}
	balance, err := s.repo.GetUserBalance(ctx, binding.UserID)
	if err != nil {
		return "", err
	}
	return s.replyPrefix(ctx, binding.UserID) + fmt.Sprintf("当前账户余额：$%.2f", balance), nil
}

// HandleUnbind 处理群内「解绑」：仅删除当前 openid 的绑定关系。
func (s *QQBotCheckInService) HandleUnbind(ctx context.Context, event QQBotEvent) (string, error) {
	ev := normalizeQQBotEvent(event)
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return "", err
	}
	if !s.allowEvent(cfg, ev) {
		return "", nil
	}
	binding, err := s.repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, ev.OpenID)
	if err != nil {
		return "", err
	}
	if binding == nil {
		return qqBotUnbindNotFoundReply, nil
	}
	deleted, err := s.repo.DeleteBindingByUser(ctx, QQBotPlatformOfficial, binding.UserID)
	if err != nil {
		return "", err
	}
	if !deleted {
		return qqBotUnbindNotFoundReply, nil
	}
	s.recordAudit(binding.UserID, "user.qq_unbind", ev)
	return s.replyPrefix(ctx, binding.UserID) + qqBotUnbindSuccessReply, nil
}

// replyPrefix 生成群回复前缀「【脱敏账号】」，身份查询失败时省略前缀以免影响主流程。
func (s *QQBotCheckInService) replyPrefix(ctx context.Context, userID int64) string {
	identity, err := s.repo.GetUserIdentity(ctx, userID)
	if err != nil {
		return ""
	}
	return "【" + qqBotReplyName(identity, userID) + "】"
}

// qqBotReplyName 优先展示脱敏用户名，其次脱敏邮箱，都为空时回退「用户 ID」。
func qqBotReplyName(identity CheckInUserIdentity, userID int64) string {
	if masked := maskCheckInIdentifier(identity.Username); masked != "" {
		return masked
	}
	if masked := maskCheckInEmail(identity.Email); masked != "" {
		return masked
	}
	return formatCheckInUserName(userID)
}

func isQQBotBindCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}

func formatQQBotCheckInSuccess(status *CheckInStatus, points int64) string {
	base := fmt.Sprintf("签到成功 +%d 积分，已连续 %d 天，累计获得 %d 积分（本月 %d 积分）", points, status.Streak, status.PointsEarned, status.MonthPoints)
	if status.NextMilestone != nil {
		return fmt.Sprintf("%s，再签 %d 天可领 %d 积分", base, status.DaysToNext, status.NextMilestone.Points)
	}
	return base + "，已解锁全部签到档位"
}

func formatQQBotAlreadyCheckedIn(status *CheckInStatus) string {
	return fmt.Sprintf("今天已经签过啦，已连续 %d 天，明天再来～", status.Streak)
}

func formatQQBotStatus(status *CheckInStatus, balance float64) string {
	state := "今日未签到"
	if status.CheckedToday {
		state = "今日已签到"
	}
	parts := []string{
		state,
		fmt.Sprintf("连续 %d 天", status.Streak),
		fmt.Sprintf("累计 %d 天", status.TotalDays),
		fmt.Sprintf("本月 %d 天", status.MonthDays),
	}
	if status.NextMilestone != nil {
		parts = append(parts, fmt.Sprintf("再签 %d 天可领 %d 积分", status.DaysToNext, status.NextMilestone.Points))
	} else {
		parts = append(parts, "已解锁全部签到档位")
	}
	parts = append(parts, fmt.Sprintf("积分 %d", status.PointsBalance), fmt.Sprintf("余额 $%.2f", balance))
	return strings.Join(parts, " · ")
}

// recordAudit 记录机器人触发的绑定/解绑审计（审计服务不可用时静默跳过）。
func (s *QQBotCheckInService) recordAudit(userID int64, action string, ev QQBotEvent) {
	if s.audit == nil {
		return
	}
	actorID := userID
	s.audit.Record(&AuditLog{
		ActorUserID: &actorID,
		ActorEmail:  formatCheckInUserName(actorID),
		ActorRole:   "user",
		AuthMethod:  AuditAuthMethodQQBot,
		Action:      action,
		Method:      "POST",
		Path:        "/api/v1/bot/qq-checkin",
		StatusCode:  200,
		Extra: map[string]any{
			"openid":       ev.OpenID,
			"group_openid": ev.GroupOpenID,
		},
	})
}
