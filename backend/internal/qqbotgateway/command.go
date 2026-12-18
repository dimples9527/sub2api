package qqbotgateway

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

// 机器人支持的命令动作（与 sub2api 的单一动作接口路径一一对应）。
const (
	ActionBind    = "bind"
	ActionCheckIn = "checkin"
	ActionStatus  = "status"
	ActionBalance = "balance"
	ActionUnbind  = "unbind"
)

// Command 是从群消息文本解析出的指令。
type Command struct {
	Action string
	Code   string // 仅 ActionBind 使用
}

var mentionPattern = regexp.MustCompile(`<@[^>]*>`)

// NormalizeContent 归一化群消息文本：去 mention、全角空格转半角、压缩空白、去句尾标点。
func NormalizeContent(raw string) string {
	text := mentionPattern.ReplaceAllString(raw, " ")
	text = strings.ReplaceAll(text, "\u3000", " ")
	text = strings.Join(strings.Fields(text), " ")
	text = strings.TrimRight(text, "。．.!！?？,，~～ ")
	// 兼容客户端把 @机器人 以可见文本带出的情况（<@...> 占位已在上方移除）。
	if strings.HasPrefix(text, "@") {
		if idx := strings.IndexByte(text, ' '); idx > 0 {
			text = strings.TrimSpace(text[idx+1:])
		}
	}
	return strings.TrimSpace(text)
}

// TriggerWords 是可后台配置的触发词集合（与 sub2api qq_bot_checkin_config.triggers 一致）。
// BindGuide 命中后调用绑定接口（不带绑定码）以回复绑定步骤；BindPrefix 后接绑定码。
type TriggerWords struct {
	CheckIn    []string `json:"checkin"`
	Status     []string `json:"status"`
	Balance    []string `json:"balance"`
	Unbind     []string `json:"unbind"`
	BindGuide  []string `json:"bind_guide"`
	BindPrefix string   `json:"bind_prefix"`
}

// DefaultTriggerWords 是拉取不到后台配置时的兜底触发词。
func DefaultTriggerWords() TriggerWords {
	return TriggerWords{
		CheckIn:    []string{"签到"},
		Status:     []string{"查询", "我的签到"},
		Balance:    []string{"余额", "查询余额"},
		Unbind:     []string{"解绑"},
		BindGuide:  []string{"绑定", "怎么绑定", "绑定教程"},
		BindPrefix: "绑定",
	}
}

func (t TriggerWords) isEmpty() bool {
	return len(t.CheckIn) == 0 && len(t.Status) == 0 && len(t.Balance) == 0 &&
		len(t.Unbind) == 0 && len(t.BindGuide) == 0 && strings.TrimSpace(t.BindPrefix) == ""
}

func normalizeTriggerWord(raw string) string {
	word := strings.ReplaceAll(strings.TrimSpace(raw), "\u3000", " ")
	word = strings.Join(strings.Fields(word), " ")
	word = strings.TrimRight(word, "。．.!！?？,，~～ ")
	return strings.TrimSpace(word)
}

func matchesTriggerWord(words []string, text string) bool {
	for _, item := range words {
		if normalizeTriggerWord(item) == text {
			return true
		}
	}
	return false
}

// ParseCommand 使用默认触发词解析群消息文本；未命中任何命令返回 false。
func ParseCommand(raw string) (Command, bool) {
	return ParseCommandWithTriggers(raw, DefaultTriggerWords())
}

// ParseCommandWithTriggers 按后台配置的触发词解析群消息文本。
// 精确匹配优先于「绑定」前缀匹配；未命中返回 false（网关不调用 sub2api）。
func ParseCommandWithTriggers(raw string, triggers TriggerWords) (Command, bool) {
	if triggers.isEmpty() {
		triggers = DefaultTriggerWords()
	}
	text := NormalizeContent(raw)
	if text == "" {
		return Command{}, false
	}
	switch {
	case matchesTriggerWord(triggers.CheckIn, text):
		return Command{Action: ActionCheckIn}, true
	case matchesTriggerWord(triggers.Status, text):
		return Command{Action: ActionStatus}, true
	case matchesTriggerWord(triggers.Balance, text):
		return Command{Action: ActionBalance}, true
	case matchesTriggerWord(triggers.Unbind, text):
		return Command{Action: ActionUnbind}, true
	case matchesTriggerWord(triggers.BindGuide, text):
		// 绑定引导词（如「绑定」「怎么绑定」）：调用绑定接口但不带绑定码，由服务端回复绑定步骤。
		return Command{Action: ActionBind}, true
	}
	prefix := normalizeTriggerWord(triggers.BindPrefix)
	if prefix == "" {
		prefix = "绑定"
	}
	if strings.HasPrefix(text, prefix) {
		code := strings.TrimSpace(strings.TrimPrefix(text, prefix))
		// 上限取邮箱地址长度（RFC 5321 上界 254），避免注册邮箱被截断；
		// 服务端仍会按绑定码/账号分别校验，这里只做容量保护。
		if len(code) > 254 {
			code = code[:254]
		}
		return Command{Action: ActionBind, Code: code}, true
	}
	return Command{}, false
}

// Author 是 QQ 群消息事件里的发送者标识。
type Author struct {
	ID           string `json:"id"`
	MemberOpenID string `json:"member_openid"`
	UnionOpenID  string `json:"union_openid"`
}

// ResolveOpenID 取发送者 openid（优先 author.id，回退 member_openid / union_openid）。
func (a Author) ResolveOpenID() string {
	for _, candidate := range []string{a.ID, a.MemberOpenID, a.UnionOpenID} {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// groupMessageEvent 是 GROUP_AT_MESSAGE_CREATE / GROUP_MESSAGE_CREATE 的事件体（仅取所需字段）。
type groupMessageEvent struct {
	ID          string `json:"id"`
	Content     string `json:"content"`
	GroupOpenID string `json:"group_openid"`
	Author      Author `json:"author"`
}

// dedupeCache 按消息 ID 在短时间窗口内去重，避免重复事件重复触发业务接口。
type dedupeCache struct {
	mu   sync.Mutex
	ttl  time.Duration
	max  int
	seen map[string]time.Time
}

func newDedupeCache(ttl time.Duration, max int) *dedupeCache {
	return &dedupeCache{ttl: ttl, max: max, seen: make(map[string]time.Time)}
}

// Seen 标记并返回该 key 是否在窗口内已出现过。
func (c *dedupeCache) Seen(key string, now time.Time) bool {
	if key == "" {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if ts, ok := c.seen[key]; ok && now.Sub(ts) < c.ttl {
		return true
	}
	if len(c.seen) >= c.max {
		cutoff := now.Add(-c.ttl)
		for k, ts := range c.seen {
			if ts.Before(cutoff) {
				delete(c.seen, k)
			}
		}
		if len(c.seen) >= c.max {
			c.seen = make(map[string]time.Time)
		}
	}
	c.seen[key] = now
	return false
}
