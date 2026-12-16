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

// QQBotCheckInConfig 是 QQ 官方机器人签到的后台配置（设置键 qq_bot_checkin_config）。
type QQBotCheckInConfig struct {
	Enabled              bool              `json:"enabled"`
	BotToken             string            `json:"bot_token"`
	GroupWhitelist       []string          `json:"group_whitelist"`
	CooldownSeconds      int               `json:"cooldown_seconds"`
	MaxRequestsPerMinute int               `json:"max_requests_per_minute"`
	BindCodeTTLMinutes   int               `json:"bind_code_ttl_minutes"`
	Triggers             QQBotTriggerWords `json:"triggers"`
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

	return &QQBotCheckInConfig{
		Enabled:              cfg.Enabled,
		BotToken:             token,
		GroupWhitelist:       whitelist,
		CooldownSeconds:      cfg.CooldownSeconds,
		MaxRequestsPerMinute: cfg.MaxRequestsPerMinute,
		BindCodeTTLMinutes:   cfg.BindCodeTTLMinutes,
		Triggers:             triggers,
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
	Enabled              bool              `json:"enabled"`
	BotTokenSet          bool              `json:"bot_token_set"`
	GroupWhitelist       []string          `json:"group_whitelist"`
	CooldownSeconds      int               `json:"cooldown_seconds"`
	MaxRequestsPerMinute int               `json:"max_requests_per_minute"`
	BindCodeTTLMinutes   int               `json:"bind_code_ttl_minutes"`
	Triggers             QQBotTriggerWords `json:"triggers"`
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
	}
}
