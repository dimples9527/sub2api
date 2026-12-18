package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// QQBotPlatformOfficial 是 QQ 官方机器人 openid 的平台标识。
	QQBotPlatformOfficial = "qq_official"

	// SettingKeyQQBotCheckInConfig 是 QQ 群签到配置在 settings 表中的键。
	SettingKeyQQBotCheckInConfig = "qq_bot_checkin_config"

	// AuditAuthMethodQQBot 标记 QQ 官方机器人回调（共享令牌鉴权）触发的操作。
	AuditAuthMethodQQBot = "qq_bot"

	qqBotDefaultCooldownSeconds    = 3
	qqBotDefaultMaxRequestsPerMin  = 20
	qqBotDefaultBindCodeTTLMinutes = 10
	qqBotMaxGroupWhitelist         = 200
	qqBotMinTokenLength            = 16
	qqBotMaxTokenLength            = 256
	qqBotMinCooldownSeconds        = 0
	qqBotMaxCooldownSeconds        = 60
	qqBotMinRequestsPerMinute      = 1
	qqBotMaxRequestsPerMinute      = 120
	qqBotMinBindCodeTTLMinutes     = 1
	qqBotMaxBindCodeTTLMinutes     = 60
	qqBotMaxTriggerWordsPerAction  = 20
	qqBotMaxTriggerWordLength      = 32
	qqBotMaxReplyTemplateLength    = 500
)

// QQBotTriggerWords 是群内文本触发词配置：网关按它把群消息映射到对应动作接口。
// BindGuide 是「绑定引导」触发词，命中后回复绑定步骤（不消耗绑定码）；
// BindPrefix 是绑定码前缀，文本以它开头时取其后内容作为绑定码（如「绑定 123456」）。
type QQBotTriggerWords struct {
	CheckIn    []string `json:"checkin"`
	Status     []string `json:"status"`
	Balance    []string `json:"balance"`
	Unbind     []string `json:"unbind"`
	BindGuide  []string `json:"bind_guide"`
	BindPrefix string   `json:"bind_prefix"`
}

// DefaultQQBotTriggerWords 返回默认触发词（与网关兜底默认值保持一致）。
func DefaultQQBotTriggerWords() QQBotTriggerWords {
	return QQBotTriggerWords{
		CheckIn:    []string{"签到"},
		Status:     []string{"查询", "我的签到"},
		Balance:    []string{"余额", "查询余额"},
		Unbind:     []string{"解绑"},
		BindGuide:  []string{"绑定", "怎么绑定", "绑定教程"},
		BindPrefix: "绑定",
	}
}

// QQBotReplyTemplates 是群内回复文案模板，字段留空时回退默认文案。
// 可用占位符：{prefix} 绑定前缀、{checkin_trigger} 首个签到触发词、{points} 本次签到积分、
// {streak} 连续签到天数、{points_earned} 累计获得积分、{month_points} 本月积分、
// {total_days} 累计签到天数、{month_days} 本月签到天数、{days_to_next} 距下一档天数、
// {next_points} 下一档积分、{next_hint} 档位提示、{points_balance} 当前积分、
// {balance} 当前余额、{state} 今日状态（已签到/未签到）。
type QQBotReplyTemplates struct {
	BindGuide         string `json:"bind_guide"`
	BindUsage         string `json:"bind_usage"`
	BindInvalid       string `json:"bind_invalid"`
	BindSuccess       string `json:"bind_success"`
	BindConflict      string `json:"bind_conflict"`
	CheckInSuccess    string `json:"checkin_success"`
	CheckInAlready    string `json:"checkin_already"`
	Status            string `json:"status"`
	Balance           string `json:"balance"`
	UnbindSuccess     string `json:"unbind_success"`
	UnbindNotFound    string `json:"unbind_not_found"`
	NextMilestoneHint string `json:"next_milestone_hint"`
	AllUnlockedHint   string `json:"all_unlocked_hint"`
}

const (
	qqBotBindGuideTemplate         = "该 QQ 尚未绑定账号。绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送「{prefix} 你的6位绑定码」（例如：{prefix} 123456）。"
	qqBotBindUsageTemplate         = "绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送「{prefix} 你的6位绑定码」（例如：{prefix} 123456）。"
	qqBotBindInvalidTemplate       = "绑定码无效或已过期，请到 sub2api 签到中心 →「QQ 群签到」重新生成绑定码，再在本群发送「{prefix} 你的6位绑定码」（例如：{prefix} 123456）。"
	qqBotBindSuccessTemplate       = "绑定成功！之后在群里发送「{checkin_trigger}」即可自动签到"
	qqBotCheckInSuccessTemplate    = "签到成功 +{points} 积分，已连续 {streak} 天，累计获得 {points_earned} 积分（本月 {month_points} 积分），{next_hint}"
	qqBotCheckInAlreadyTemplate    = "今天已经签过啦，已连续 {streak} 天，明天再来～"
	qqBotStatusTemplate            = "今日{state} · 连续 {streak} 天 · 累计 {total_days} 天 · 本月 {month_days} 天 · {next_hint} · 积分 {points_balance} · 余额 ${balance}"
	qqBotBalanceTemplate           = "当前账户余额：${balance}"
	qqBotNextMilestoneHintTemplate = "再签 {days_to_next} 天可领 {next_points} 积分"
	qqBotAllUnlockedHintTemplate   = "已解锁全部签到档位"
)

// DefaultQQBotReplyTemplates 返回默认回复文案模板（与既有硬编码文案保持一致）。
func DefaultQQBotReplyTemplates() QQBotReplyTemplates {
	return QQBotReplyTemplates{
		BindGuide:         qqBotBindGuideTemplate,
		BindUsage:         qqBotBindUsageTemplate,
		BindInvalid:       qqBotBindInvalidTemplate,
		BindSuccess:       qqBotBindSuccessTemplate,
		BindConflict:      qqBotBindConflictReply,
		CheckInSuccess:    qqBotCheckInSuccessTemplate,
		CheckInAlready:    qqBotCheckInAlreadyTemplate,
		Status:            qqBotStatusTemplate,
		Balance:           qqBotBalanceTemplate,
		UnbindSuccess:     qqBotUnbindSuccessReply,
		UnbindNotFound:    qqBotUnbindNotFoundReply,
		NextMilestoneHint: qqBotNextMilestoneHintTemplate,
		AllUnlockedHint:   qqBotAllUnlockedHintTemplate,
	}
}

func firstNonEmptyTemplate(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	return fallback
}

// qqBotReplyTemplatesOrDefault 逐字段补齐空模板（兼容旧配置与直接构造的配置）。
func qqBotReplyTemplatesOrDefault(input QQBotReplyTemplates) QQBotReplyTemplates {
	defaults := DefaultQQBotReplyTemplates()
	return QQBotReplyTemplates{
		BindGuide:         firstNonEmptyTemplate(input.BindGuide, defaults.BindGuide),
		BindUsage:         firstNonEmptyTemplate(input.BindUsage, defaults.BindUsage),
		BindInvalid:       firstNonEmptyTemplate(input.BindInvalid, defaults.BindInvalid),
		BindSuccess:       firstNonEmptyTemplate(input.BindSuccess, defaults.BindSuccess),
		BindConflict:      firstNonEmptyTemplate(input.BindConflict, defaults.BindConflict),
		CheckInSuccess:    firstNonEmptyTemplate(input.CheckInSuccess, defaults.CheckInSuccess),
		CheckInAlready:    firstNonEmptyTemplate(input.CheckInAlready, defaults.CheckInAlready),
		Status:            firstNonEmptyTemplate(input.Status, defaults.Status),
		Balance:           firstNonEmptyTemplate(input.Balance, defaults.Balance),
		UnbindSuccess:     firstNonEmptyTemplate(input.UnbindSuccess, defaults.UnbindSuccess),
		UnbindNotFound:    firstNonEmptyTemplate(input.UnbindNotFound, defaults.UnbindNotFound),
		NextMilestoneHint: firstNonEmptyTemplate(input.NextMilestoneHint, defaults.NextMilestoneHint),
		AllUnlockedHint:   firstNonEmptyTemplate(input.AllUnlockedHint, defaults.AllUnlockedHint),
	}
}

func normalizeQQBotReplyTemplates(input QQBotReplyTemplates) (QQBotReplyTemplates, error) {
	defaults := DefaultQQBotReplyTemplates()
	normalize := func(label, raw, fallback string) (string, error) {
		text := strings.TrimSpace(raw)
		if text == "" {
			return fallback, nil
		}
		if utf8.RuneCountInString(text) > qqBotMaxReplyTemplateLength {
			return "", fmt.Errorf("%s回复模板过长（最多 %d 个字符）", label, qqBotMaxReplyTemplateLength)
		}
		return text, nil
	}

	bindGuide, err := normalize("绑定引导", input.BindGuide, defaults.BindGuide)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	bindUsage, err := normalize("绑定格式提示", input.BindUsage, defaults.BindUsage)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	bindInvalid, err := normalize("绑定码无效", input.BindInvalid, defaults.BindInvalid)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	bindSuccess, err := normalize("绑定成功", input.BindSuccess, defaults.BindSuccess)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	bindConflict, err := normalize("绑定冲突", input.BindConflict, defaults.BindConflict)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	checkInSuccess, err := normalize("签到成功", input.CheckInSuccess, defaults.CheckInSuccess)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	checkInAlready, err := normalize("重复签到", input.CheckInAlready, defaults.CheckInAlready)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	status, err := normalize("状态查询", input.Status, defaults.Status)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	balance, err := normalize("余额查询", input.Balance, defaults.Balance)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	unbindSuccess, err := normalize("解绑成功", input.UnbindSuccess, defaults.UnbindSuccess)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	unbindNotFound, err := normalize("未绑定提示", input.UnbindNotFound, defaults.UnbindNotFound)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	nextMilestoneHint, err := normalize("档位提示", input.NextMilestoneHint, defaults.NextMilestoneHint)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}
	allUnlockedHint, err := normalize("档位全部解锁", input.AllUnlockedHint, defaults.AllUnlockedHint)
	if err != nil {
		return QQBotReplyTemplates{}, err
	}

	return QQBotReplyTemplates{
		BindGuide:         bindGuide,
		BindUsage:         bindUsage,
		BindInvalid:       bindInvalid,
		BindSuccess:       bindSuccess,
		BindConflict:      bindConflict,
		CheckInSuccess:    checkInSuccess,
		CheckInAlready:    checkInAlready,
		Status:            status,
		Balance:           balance,
		UnbindSuccess:     unbindSuccess,
		UnbindNotFound:    unbindNotFound,
		NextMilestoneHint: nextMilestoneHint,
		AllUnlockedHint:   allUnlockedHint,
	}, nil
}

// QQBotCheckInConfig 是 QQ 官方机器人签到的后台配置（设置键 qq_bot_checkin_config）。
type QQBotCheckInConfig struct {
	Enabled              bool                `json:"enabled"`
	BotToken             string              `json:"bot_token"`
	GroupWhitelist       []string            `json:"group_whitelist"`
	CooldownSeconds      int                 `json:"cooldown_seconds"`
	MaxRequestsPerMinute int                 `json:"max_requests_per_minute"`
	BindCodeTTLMinutes   int                 `json:"bind_code_ttl_minutes"`
	Triggers             QQBotTriggerWords   `json:"triggers"`
	Replies              QQBotReplyTemplates `json:"replies"`
}

// DefaultQQBotCheckInConfig 返回默认配置：关闭、空白名单（fail-closed）。
func DefaultQQBotCheckInConfig() *QQBotCheckInConfig {
	return &QQBotCheckInConfig{
		Enabled:              false,
		BotToken:             "",
		GroupWhitelist:       []string{},
		CooldownSeconds:      qqBotDefaultCooldownSeconds,
		MaxRequestsPerMinute: qqBotDefaultMaxRequestsPerMin,
		BindCodeTTLMinutes:   qqBotDefaultBindCodeTTLMinutes,
		Triggers:             DefaultQQBotTriggerWords(),
		Replies:              DefaultQQBotReplyTemplates(),
	}
}

func isZeroQQBotTriggerWords(input QQBotTriggerWords) bool {
	return len(input.CheckIn) == 0 && len(input.Status) == 0 && len(input.Balance) == 0 &&
		len(input.Unbind) == 0 && len(input.BindGuide) == 0 && strings.TrimSpace(input.BindPrefix) == ""
}

func normalizeQQBotTriggerWord(raw string) string {
	word := strings.ReplaceAll(strings.TrimSpace(raw), "\u3000", " ")
	word = strings.Join(strings.Fields(word), " ")
	word = strings.TrimRight(word, "。．.!！?？,，~～ ")
	return strings.TrimSpace(word)
}

func normalizeQQBotTriggerWords(input QQBotTriggerWords) (QQBotTriggerWords, error) {
	// 旧配置没有 triggers 字段（零值）时回落默认触发词，保证升级不改变行为。
	if isZeroQQBotTriggerWords(input) {
		return DefaultQQBotTriggerWords(), nil
	}
	seen := make(map[string]string, 16)
	normalizeList := func(label string, raw []string) ([]string, error) {
		words := make([]string, 0, len(raw))
		for _, item := range raw {
			word := normalizeQQBotTriggerWord(item)
			if word == "" {
				continue
			}
			if utf8.RuneCountInString(word) > qqBotMaxTriggerWordLength {
				return nil, fmt.Errorf("%s触发词「%s」过长（最多 %d 个字符）", label, word, qqBotMaxTriggerWordLength)
			}
			if prev, exists := seen[word]; exists {
				if prev == label {
					continue
				}
				return nil, fmt.Errorf("触发词「%s」不能同时用于%s与%s", word, prev, label)
			}
			seen[word] = label
			words = append(words, word)
		}
		if len(words) > qqBotMaxTriggerWordsPerAction {
			return nil, fmt.Errorf("%s触发词最多 %d 个", label, qqBotMaxTriggerWordsPerAction)
		}
		return words, nil
	}

	checkIn, err := normalizeList("签到", input.CheckIn)
	if err != nil {
		return QQBotTriggerWords{}, err
	}
	if len(checkIn) == 0 {
		return QQBotTriggerWords{}, errors.New("至少保留一个签到触发词")
	}
	status, err := normalizeList("查询", input.Status)
	if err != nil {
		return QQBotTriggerWords{}, err
	}
	balance, err := normalizeList("余额", input.Balance)
	if err != nil {
		return QQBotTriggerWords{}, err
	}
	unbind, err := normalizeList("解绑", input.Unbind)
	if err != nil {
		return QQBotTriggerWords{}, err
	}

	// 绑定引导触发词：允许与绑定前缀相同（如默认都含「绑定」），但不允许与上述动作触发词重复。
	guideSeen := make(map[string]struct{}, len(input.BindGuide))
	bindGuide := make([]string, 0, len(input.BindGuide))
	for _, item := range input.BindGuide {
		word := normalizeQQBotTriggerWord(item)
		if word == "" {
			continue
		}
		if utf8.RuneCountInString(word) > qqBotMaxTriggerWordLength {
			return QQBotTriggerWords{}, fmt.Errorf("绑定引导触发词「%s」过长（最多 %d 个字符）", word, qqBotMaxTriggerWordLength)
		}
		if prev, exists := seen[word]; exists {
			return QQBotTriggerWords{}, fmt.Errorf("触发词「%s」不能同时用于%s与绑定引导", word, prev)
		}
		if _, exists := guideSeen[word]; exists {
			continue
		}
		guideSeen[word] = struct{}{}
		bindGuide = append(bindGuide, word)
	}
	if len(bindGuide) > qqBotMaxTriggerWordsPerAction {
		return QQBotTriggerWords{}, fmt.Errorf("绑定引导触发词最多 %d 个", qqBotMaxTriggerWordsPerAction)
	}

	prefix := normalizeQQBotTriggerWord(input.BindPrefix)
	if prefix == "" {
		return QQBotTriggerWords{}, errors.New("绑定前缀不能为空（例如「绑定」，群内发送「绑定 123456」）")
	}
	if utf8.RuneCountInString(prefix) > qqBotMaxTriggerWordLength {
		return QQBotTriggerWords{}, fmt.Errorf("绑定前缀过长（最多 %d 个字符）", qqBotMaxTriggerWordLength)
	}
	if prev, exists := seen[prefix]; exists {
		return QQBotTriggerWords{}, fmt.Errorf("绑定前缀「%s」不能与%s触发词重复", prefix, prev)
	}

	return QQBotTriggerWords{
		CheckIn:    checkIn,
		Status:     status,
		Balance:    balance,
		Unbind:     unbind,
		BindGuide:  bindGuide,
		BindPrefix: prefix,
	}, nil
}

func cloneQQBotTriggerWords(input QQBotTriggerWords) QQBotTriggerWords {
	clone := func(items []string) []string {
		if items == nil {
			return []string{}
		}
		return append([]string{}, items...)
	}
	return QQBotTriggerWords{
		CheckIn:    clone(input.CheckIn),
		Status:     clone(input.Status),
		Balance:    clone(input.Balance),
		Unbind:     clone(input.Unbind),
		BindGuide:  clone(input.BindGuide),
		BindPrefix: input.BindPrefix,
	}
}

func normalizeQQBotCheckInConfig(cfg *QQBotCheckInConfig) (*QQBotCheckInConfig, error) {
	if cfg == nil {
		return nil, errors.New("QQ 机器人配置不能为空")
	}
	token := strings.TrimSpace(cfg.BotToken)
	if token != "" && (len(token) < qqBotMinTokenLength || len(token) > qqBotMaxTokenLength) {
		return nil, fmt.Errorf("机器人调用令牌长度需为 %d–%d 个字符", qqBotMinTokenLength, qqBotMaxTokenLength)
	}
	if cfg.Enabled && token == "" {
		return nil, errors.New("启用 QQ 机器人签到前需填写机器人调用令牌")
	}
	if cfg.CooldownSeconds < qqBotMinCooldownSeconds || cfg.CooldownSeconds > qqBotMaxCooldownSeconds {
		return nil, fmt.Errorf("冷却时间需在 %d–%d 秒之间", qqBotMinCooldownSeconds, qqBotMaxCooldownSeconds)
	}
	if cfg.MaxRequestsPerMinute < qqBotMinRequestsPerMinute || cfg.MaxRequestsPerMinute > qqBotMaxRequestsPerMinute {
		return nil, fmt.Errorf("每分钟调用上限需在 %d–%d 之间", qqBotMinRequestsPerMinute, qqBotMaxRequestsPerMinute)
	}
	if cfg.BindCodeTTLMinutes < qqBotMinBindCodeTTLMinutes || cfg.BindCodeTTLMinutes > qqBotMaxBindCodeTTLMinutes {
		return nil, fmt.Errorf("绑定码有效期需在 %d–%d 分钟之间", qqBotMinBindCodeTTLMinutes, qqBotMaxBindCodeTTLMinutes)
	}

	whitelist := make([]string, 0, len(cfg.GroupWhitelist))
	seen := make(map[string]struct{}, len(cfg.GroupWhitelist))
	for _, raw := range cfg.GroupWhitelist {
		group := strings.TrimSpace(raw)
		if group == "" {
			continue
		}
		if _, ok := seen[group]; ok {
			continue
		}
		seen[group] = struct{}{}
		whitelist = append(whitelist, group)
	}
	if len(whitelist) > qqBotMaxGroupWhitelist {
		return nil, fmt.Errorf("群白名单最多 %d 个", qqBotMaxGroupWhitelist)
	}

	triggers, err := normalizeQQBotTriggerWords(cfg.Triggers)
	if err != nil {
		return nil, err
	}
	replies, err := normalizeQQBotReplyTemplates(cfg.Replies)
	if err != nil {
		return nil, err
	}

	return &QQBotCheckInConfig{
		Enabled:              cfg.Enabled,
		BotToken:             token,
		GroupWhitelist:       whitelist,
		CooldownSeconds:      cfg.CooldownSeconds,
		MaxRequestsPerMinute: cfg.MaxRequestsPerMinute,
		BindCodeTTLMinutes:   cfg.BindCodeTTLMinutes,
		Triggers:             triggers,
		Replies:              replies,
	}, nil
}

// GetConfig 读取 QQ 机器人配置；未配置或数据非法时回落默认配置（关闭）。
func (s *QQBotCheckInService) GetConfig(ctx context.Context) (*QQBotCheckInConfig, error) {
	if s.settings == nil {
		return DefaultQQBotCheckInConfig(), nil
	}
	raw, err := s.settings.GetValue(ctx, SettingKeyQQBotCheckInConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return DefaultQQBotCheckInConfig(), nil
		}
		return nil, err
	}
	var cfg QQBotCheckInConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return DefaultQQBotCheckInConfig(), nil
	}
	normalized, err := normalizeQQBotCheckInConfig(&cfg)
	if err != nil {
		return DefaultQQBotCheckInConfig(), nil
	}
	return normalized, nil
}

// UpdateConfig 校验并持久化 QQ 机器人配置。
func (s *QQBotCheckInService) UpdateConfig(ctx context.Context, cfg *QQBotCheckInConfig) (*QQBotCheckInConfig, error) {
	normalized, err := normalizeQQBotCheckInConfig(cfg)
	if err != nil {
		return nil, err
	}
	if s.settings != nil {
		raw, err := json.Marshal(normalized)
		if err != nil {
			return nil, err
		}
		if err := s.settings.Set(ctx, SettingKeyQQBotCheckInConfig, string(raw)); err != nil {
			return nil, err
		}
	}
	return normalized, nil
}

// QQBotCheckInConfigView 是管理端返回的脱敏配置（不回显令牌明文）。
type QQBotCheckInConfigView struct {
	Enabled              bool                `json:"enabled"`
	BotTokenSet          bool                `json:"bot_token_set"`
	GroupWhitelist       []string            `json:"group_whitelist"`
	CooldownSeconds      int                 `json:"cooldown_seconds"`
	MaxRequestsPerMinute int                 `json:"max_requests_per_minute"`
	BindCodeTTLMinutes   int                 `json:"bind_code_ttl_minutes"`
	Triggers             QQBotTriggerWords   `json:"triggers"`
	Replies              QQBotReplyTemplates `json:"replies"`
}

// BuildQQBotCheckInConfigView 将完整配置转为管理端脱敏视图。
func BuildQQBotCheckInConfigView(cfg *QQBotCheckInConfig) QQBotCheckInConfigView {
	if cfg == nil {
		cfg = DefaultQQBotCheckInConfig()
	}
	whitelist := cfg.GroupWhitelist
	if whitelist == nil {
		whitelist = []string{}
	}
	triggers := cfg.Triggers
	if isZeroQQBotTriggerWords(triggers) {
		triggers = DefaultQQBotTriggerWords()
	}
	return QQBotCheckInConfigView{
		Enabled:              cfg.Enabled,
		BotTokenSet:          cfg.BotToken != "",
		GroupWhitelist:       append([]string(nil), whitelist...),
		CooldownSeconds:      cfg.CooldownSeconds,
		MaxRequestsPerMinute: cfg.MaxRequestsPerMinute,
		BindCodeTTLMinutes:   cfg.BindCodeTTLMinutes,
		Triggers:             cloneQQBotTriggerWords(triggers),
		Replies:              qqBotReplyTemplatesOrDefault(cfg.Replies),
	}
}
