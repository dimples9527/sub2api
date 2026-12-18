package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestQQBotTriggerWordsConfig(t *testing.T) {
	ctx := context.Background()
	svc, _, settings, _ := newQQBotTestFixture()

	cfg, err := svc.GetConfig(ctx)
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	// 测试桩里的旧配置没有 triggers 字段，必须回落默认触发词。
	if len(cfg.Triggers.CheckIn) != 1 || cfg.Triggers.CheckIn[0] != "签到" ||
		len(cfg.Triggers.Status) != 2 || cfg.Triggers.Status[1] != "我的签到" ||
		len(cfg.Triggers.Balance) != 2 || cfg.Triggers.Balance[0] != "余额" ||
		len(cfg.Triggers.Unbind) != 1 || cfg.Triggers.Unbind[0] != "解绑" || cfg.Triggers.BindPrefix != "绑定" ||
		len(cfg.Triggers.BindGuide) != 3 || cfg.Triggers.BindGuide[0] != "绑定" || cfg.Triggers.BindGuide[1] != "怎么绑定" {
		t.Fatalf("unexpected default triggers: %+v", cfg.Triggers)
	}

	custom := *qqBotTestConfig()
	custom.Triggers = QQBotTriggerWords{
		CheckIn:    []string{" 打卡 ", "签到", "打卡", "打卡！"},
		Status:     []string{"状态"},
		Balance:    []string{},
		Unbind:     []string{"取消绑定"},
		BindGuide:  []string{"怎么绑定", "绑定", "怎么绑定！", "绑定教程"},
		BindPrefix: " 关联 ",
	}
	updated, err := svc.UpdateConfig(ctx, &custom)
	if err != nil {
		t.Fatalf("UpdateConfig custom triggers: %v", err)
	}
	if len(updated.Triggers.CheckIn) != 2 || updated.Triggers.CheckIn[0] != "打卡" || updated.Triggers.CheckIn[1] != "签到" {
		t.Fatalf("checkin triggers not normalized/deduped: %+v", updated.Triggers.CheckIn)
	}
	if updated.Triggers.BindPrefix != "关联" || len(updated.Triggers.Status) != 1 || len(updated.Triggers.Unbind) != 1 {
		t.Fatalf("unexpected normalized triggers: %+v", updated.Triggers)
	}
	if len(updated.Triggers.BindGuide) != 3 || updated.Triggers.BindGuide[0] != "怎么绑定" || updated.Triggers.BindGuide[2] != "绑定教程" {
		t.Fatalf("bind guide triggers not normalized/deduped: %+v", updated.Triggers.BindGuide)
	}
	// 绑定引导文案跟随配置的绑定前缀（关联 123456），不写死「绑定」。
	guideReply, err := svc.HandleCheckIn(ctx, QQBotEvent{OpenID: "OPENID_UNBOUND_2", GroupOpenID: "GROUP_1"})
	if err != nil || !strings.Contains(guideReply, "关联 你的6位绑定码") {
		t.Fatalf("guide reply should use configured bind prefix: %q err=%v", guideReply, err)
	}
	usageReply, err := svc.HandleBind(ctx, QQBotEvent{OpenID: "OPENID_UNBOUND_2", GroupOpenID: "GROUP_1"}, "12ab")
	if err != nil || !strings.Contains(usageReply, "关联 你的6位绑定码") {
		t.Fatalf("usage reply should use configured bind prefix: %q err=%v", usageReply, err)
	}
	reloaded, err := svc.GetConfig(ctx)
	if err != nil || reloaded.Triggers.BindPrefix != "关联" || len(reloaded.Triggers.CheckIn) != 2 {
		t.Fatalf("reloaded triggers mismatch: %+v err=%v", reloaded, err)
	}
	view := BuildQQBotCheckInConfigView(reloaded)
	if view.Triggers.BindPrefix != "关联" || len(view.Triggers.CheckIn) != 2 {
		t.Fatalf("view triggers mismatch: %+v", view.Triggers)
	}
	// 返回的是副本，修改视图不影响原配置。
	view.Triggers.CheckIn[0] = "hacked"
	if reloaded.Triggers.CheckIn[0] != "打卡" {
		t.Fatalf("view triggers must be a copy")
	}

	invalid := []QQBotTriggerWords{
		{CheckIn: []string{}, Status: []string{"查询"}, BindPrefix: "绑定"},        // 无签到触发词
		{CheckIn: []string{"签到"}, Status: []string{"签到"}, BindPrefix: "绑定"},    // 跨动作重复
		{CheckIn: []string{"签到"}, BindPrefix: ""},                              // 绑定前缀为空
		{CheckIn: []string{"签到"}, BindPrefix: "签到"},                            // 前缀与触发词冲突
		{CheckIn: []string{"签到"}, BindGuide: []string{"签到"}, BindPrefix: "绑定"}, // 绑定引导与签到触发词冲突
		{CheckIn: []string{strings.Repeat("长", 33)}, BindPrefix: "绑定"},         // 过长
		{CheckIn: make([]string, 0, 21), BindPrefix: "绑定"},                     // 数量超限占位（下面填充）
	}
	for i := 0; i < 21; i++ {
		invalid[6].CheckIn = append(invalid[6].CheckIn, fmt.Sprintf("签到%d", i))
	}
	for i, triggers := range invalid {
		cfg := *qqBotTestConfig()
		cfg.Triggers = triggers
		if _, err := svc.UpdateConfig(ctx, &cfg); err == nil {
			t.Fatalf("invalid triggers case %d should fail: %+v", i, triggers)
		}
	}

	// 存储为旧 JSON（无 triggers）时读取仍回落默认值。
	settings.values[SettingKeyQQBotCheckInConfig] = `{"enabled":true,"bot_token":"` + qqBotTestToken + `","group_whitelist":["GROUP_1"],"cooldown_seconds":0,"max_requests_per_minute":100,"bind_code_ttl_minutes":10}`
	legacy, err := svc.GetConfig(ctx)
	if err != nil || legacy.Triggers.BindPrefix != "绑定" || len(legacy.Triggers.CheckIn) != 1 {
		t.Fatalf("legacy config should default triggers: %+v err=%v", legacy, err)
	}

	// 网关拉取触发词接口：仅校验共享令牌。
	commands, err := svc.GetBotCommands(ctx, qqBotTestToken)
	if err != nil || commands.BindPrefix != "绑定" {
		t.Fatalf("GetBotCommands: %+v err=%v", commands, err)
	}
	if _, err := svc.GetBotCommands(ctx, "wrong-token-000000"); !errors.Is(err, ErrQQBotInvalidToken) {
		t.Fatalf("wrong token should be rejected, got %v", err)
	}
}

func TestQQBotConfigDefaultsAndValidation(t *testing.T) {
	ctx := context.Background()
	repo := newStubQQBotRepo()
	checkIn := NewCheckInService(newStubCheckInRepo(), nil, nil, nil)
	svc := NewQQBotCheckInService(repo, checkIn, newStubSettingRepo(), nil)

	// 未配置时默认关闭，冷却 3s、每分钟 20 次、绑定码 10 分钟。
	cfg, err := svc.GetConfig(ctx)
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfg.Enabled || cfg.BotToken != "" || len(cfg.GroupWhitelist) != 0 ||
		cfg.CooldownSeconds != 3 || cfg.MaxRequestsPerMinute != 20 || cfg.BindCodeTTLMinutes != 10 {
		t.Fatalf("unexpected default config: %+v", cfg)
	}

	invalid := []*QQBotCheckInConfig{
		nil,
		{Enabled: true, MaxRequestsPerMinute: 20, BindCodeTTLMinutes: 10},
		{Enabled: true, BotToken: "short", MaxRequestsPerMinute: 20, BindCodeTTLMinutes: 10},
		{BotToken: "0123456789abcdef", CooldownSeconds: -1, MaxRequestsPerMinute: 20, BindCodeTTLMinutes: 10},
		{BotToken: "0123456789abcdef", CooldownSeconds: 61, MaxRequestsPerMinute: 20, BindCodeTTLMinutes: 10},
		{BotToken: "0123456789abcdef", CooldownSeconds: 3, MaxRequestsPerMinute: 0, BindCodeTTLMinutes: 10},
		{BotToken: "0123456789abcdef", CooldownSeconds: 3, MaxRequestsPerMinute: 121, BindCodeTTLMinutes: 10},
		{BotToken: "0123456789abcdef", CooldownSeconds: 3, MaxRequestsPerMinute: 20, BindCodeTTLMinutes: 0},
		{BotToken: "0123456789abcdef", CooldownSeconds: 3, MaxRequestsPerMinute: 20, BindCodeTTLMinutes: 61},
	}
	for i, input := range invalid {
		if _, err := svc.UpdateConfig(ctx, input); err == nil {
			t.Fatalf("case %d: expected validation error", i)
		}
	}

	updated, err := svc.UpdateConfig(ctx, &QQBotCheckInConfig{
		Enabled:              true,
		BotToken:             "  0123456789abcdef  ",
		GroupWhitelist:       []string{" G1 ", "", "G1", "G2"},
		CooldownSeconds:      0,
		MaxRequestsPerMinute: 30,
		BindCodeTTLMinutes:   15,
	})
	if err != nil {
		t.Fatalf("UpdateConfig: %v", err)
	}
	if updated.BotToken != "0123456789abcdef" || len(updated.GroupWhitelist) != 2 ||
		updated.GroupWhitelist[0] != "G1" || updated.GroupWhitelist[1] != "G2" {
		t.Fatalf("config not normalized: %+v", updated)
	}

	reloaded, err := svc.GetConfig(ctx)
	if err != nil {
		t.Fatalf("GetConfig reload: %v", err)
	}
	if !reloaded.Enabled || reloaded.MaxRequestsPerMinute != 30 || reloaded.BindCodeTTLMinutes != 15 || reloaded.CooldownSeconds != 0 {
		t.Fatalf("reloaded config mismatch: %+v", reloaded)
	}

	view := BuildQQBotCheckInConfigView(reloaded)
	if !view.BotTokenSet || view.Enabled != true || len(view.GroupWhitelist) != 2 {
		t.Fatalf("unexpected admin view: %+v", view)
	}
	if raw, _ := json.Marshal(view); strings.Contains(string(raw), "0123456789abcdef") {
		t.Fatalf("admin view must not expose bot token: %s", raw)
	}

	// 存储内容损坏时回落默认配置（关闭），避免误放行。
	settings := newStubSettingRepo()
	settings.values[SettingKeyQQBotCheckInConfig] = "{broken"
	svcBroken := NewQQBotCheckInService(repo, checkIn, settings, nil)
	brokenCfg, err := svcBroken.GetConfig(ctx)
	if err != nil || brokenCfg.Enabled {
		t.Fatalf("corrupted config should fall back to disabled default: %+v, %v", brokenCfg, err)
	}
}

func TestQQBotAuthorize(t *testing.T) {
	ctx := context.Background()
	svc, _, settings, _ := newQQBotTestFixture()

	// 正常放行。
	if err := svc.Authorize(ctx, qqBotTestToken, "GROUP_1"); err != nil {
		t.Fatalf("expected valid token and group: %v", err)
	}
	// 令牌错误。
	if err := svc.Authorize(ctx, "wrong-token-000000", "GROUP_1"); !errors.Is(err, ErrQQBotInvalidToken) {
		t.Fatalf("expected invalid token, got %v", err)
	}
	// 群不在白名单 / 群为空。
	if err := svc.Authorize(ctx, qqBotTestToken, "GROUP_OTHER"); !errors.Is(err, ErrQQBotGroupNotAllowed) {
		t.Fatalf("expected group not allowed, got %v", err)
	}
	if err := svc.Authorize(ctx, qqBotTestToken, ""); !errors.Is(err, ErrQQBotGroupNotAllowed) {
		t.Fatalf("expected empty group rejected, got %v", err)
	}
	// 关闭功能。
	disabled := *qqBotTestConfig()
	disabled.Enabled = false
	raw, _ := json.Marshal(disabled)
	settings.values[SettingKeyQQBotCheckInConfig] = string(raw)
	if err := svc.Authorize(ctx, qqBotTestToken, "GROUP_1"); !errors.Is(err, ErrQQBotDisabled) {
		t.Fatalf("expected disabled, got %v", err)
	}
	// 启用但白名单为空 → fail-closed 拒绝所有群。
	emptyWhitelist := *qqBotTestConfig()
	emptyWhitelist.GroupWhitelist = []string{}
	raw, _ = json.Marshal(emptyWhitelist)
	settings.values[SettingKeyQQBotCheckInConfig] = string(raw)
	if err := svc.Authorize(ctx, qqBotTestToken, "GROUP_1"); !errors.Is(err, ErrQQBotGroupNotAllowed) {
		t.Fatalf("empty whitelist must reject all groups, got %v", err)
	}
}

func TestQQBotBindCodeAndBindFlow(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, audit := newQQBotTestFixture()
	repo.identities[42] = CheckInUserIdentity{Username: "zhongyijun"}

	code, err := svc.CreateBindCode(ctx, 42)
	if err != nil {
		t.Fatalf("CreateBindCode: %v", err)
	}
	if !isQQBotBindCode(code.Code) {
		t.Fatalf("expected 6-digit code, got %q", code.Code)
	}
	if ttl := code.ExpiresAt.Sub(svc.now()); ttl != 10*time.Minute {
		t.Fatalf("expected 10m ttl, got %s", ttl)
	}
	drainQQBotAudit(audit)

	// 旧码应随重新生成失效。
	oldCode := code.Code
	second, err := svc.CreateBindCode(ctx, 42)
	if err != nil {
		t.Fatalf("CreateBindCode second: %v", err)
	}
	if _, ok, err := repo.BindByCode(ctx, QQBotPlatformOfficial, oldCode, "OPENID_A", "GROUP_1", svc.now()); err != nil || ok {
		t.Fatalf("old code must be invalidated, ok=%v err=%v", ok, err)
	}

	ev := QQBotEvent{OpenID: "OPENID_A", GroupOpenID: "GROUP_1"}
	// 格式错误 / 错误码。
	if reply, err := svc.HandleBind(ctx, ev, "12ab"); err != nil || reply != formatQQBotBindUsage("绑定") {
		t.Fatalf("invalid format reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleBind(ctx, ev, "000000"); err != nil || reply != formatQQBotBindInvalid("绑定") {
		t.Fatalf("wrong code reply=%q err=%v", reply, err)
	}
	// 正确绑定。
	if reply, err := svc.HandleBind(ctx, ev, second.Code); err != nil || reply != "【z***】绑定成功！之后在群里发送「签到」即可自动签到" {
		t.Fatalf("bind reply=%q err=%v", reply, err)
	}
	binding, err := repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, "OPENID_A")
	if err != nil || binding == nil || binding.UserID != 42 || binding.BoundGroupOpenID != "GROUP_1" {
		t.Fatalf("unexpected binding: %+v err=%v", binding, err)
	}
	// 同码不可重复使用。
	if reply, err := svc.HandleBind(ctx, ev, second.Code); err != nil || reply != formatQQBotBindInvalid("绑定") {
		t.Fatalf("reused code reply=%q err=%v", reply, err)
	}
	entries := drainQQBotAudit(audit)
	if len(entries) != 1 || entries[0].Action != "user.qq_bind" || entries[0].AuthMethod != AuditAuthMethodQQBot ||
		entries[0].Extra["openid"] != "OPENID_A" || entries[0].Extra["group_openid"] != "GROUP_1" {
		t.Fatalf("unexpected bind audit: %+v", entries)
	}

	// 群内解绑。
	if reply, err := svc.HandleUnbind(ctx, ev); err != nil || reply != "【z***】"+qqBotUnbindSuccessReply {
		t.Fatalf("unbind reply=%q err=%v", reply, err)
	}
	if binding, _ := repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, "OPENID_A"); binding != nil {
		t.Fatalf("binding should be removed: %+v", binding)
	}
	if reply, err := svc.HandleUnbind(ctx, ev); err != nil || reply != qqBotUnbindNotFoundReply {
		t.Fatalf("repeat unbind reply=%q err=%v", reply, err)
	}
	drainQQBotAudit(audit)
}

func TestQQBotBindByAccount(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, audit := newQQBotTestFixture()
	repo.accounts["user77@example.com"] = 77
	repo.accounts["user88@example.com"] = 88
	repo.identities[77] = CheckInUserIdentity{Username: "alice77"}
	repo.identities[88] = CheckInUserIdentity{Email: "user88@example.com"}
	drainQQBotAudit(audit)

	ev := QQBotEvent{OpenID: "OPENID_ACC", GroupOpenID: "GROUP_1"}

	// 账号不存在 / 非邮箱文本统一回落，不暴露「账号直绑」能力。
	if reply, err := svc.HandleBind(ctx, ev, "nobody@example.com"); err != nil || reply != formatQQBotBindInvalid("绑定") {
		t.Fatalf("unknown account reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleBind(ctx, ev, "not-an-email"); err != nil || reply != formatQQBotBindUsage("绑定") {
		t.Fatalf("non-email reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleBind(ctx, ev, "a@b"); err != nil || reply != formatQQBotBindUsage("绑定") {
		t.Fatalf("short account reply=%q err=%v", reply, err)
	}

	// 大小写 + 首尾空格归一化后按邮箱直绑成功。
	if reply, err := svc.HandleBind(ctx, ev, "  USER77@Example.COM  "); err != nil || reply != "【a***】绑定成功！之后在群里发送「签到」即可自动签到" {
		t.Fatalf("account bind reply=%q err=%v", reply, err)
	}
	if binding, err := repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, "OPENID_ACC"); err != nil || binding == nil || binding.UserID != 77 {
		t.Fatalf("unexpected binding: %+v err=%v", binding, err)
	}

	// 同一 QQ 改绑另一账号：旧账号的一对一关系被清除。
	if reply, err := svc.HandleBind(ctx, ev, "user88@example.com"); err != nil || !strings.Contains(reply, "绑定成功") {
		t.Fatalf("rebind reply=%q err=%v", reply, err)
	}
	if binding, _ := repo.GetBindingByUser(ctx, QQBotPlatformOfficial, 77); binding != nil {
		t.Fatalf("old account binding should be removed: %+v", binding)
	}
	if binding, _ := repo.GetBindingByOpenID(ctx, QQBotPlatformOfficial, "OPENID_ACC"); binding == nil || binding.UserID != 88 {
		t.Fatalf("rebind should point to user 88: %+v", binding)
	}

	if entries := drainQQBotAudit(audit); len(entries) != 2 || entries[0].Action != "user.qq_bind" {
		t.Fatalf("unexpected bind audits: %+v", entries)
	}
}

func TestQQBotBindConflictAndExpiredCode(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, _ := newQQBotTestFixture()
	ev := QQBotEvent{OpenID: "OPENID_B", GroupOpenID: "GROUP_1"}

	// 过期码。
	repo.codes["123456"] = &stubQQBotBindCode{userID: 7, expiresAt: svc.now().Add(-time.Second)}
	if reply, err := svc.HandleBind(ctx, ev, "123456"); err != nil || reply != formatQQBotBindInvalid("绑定") {
		t.Fatalf("expired code reply=%q err=%v", reply, err)
	}

	// 并发唯一约束冲突。
	repo.codes["222222"] = &stubQQBotBindCode{userID: 7, expiresAt: svc.now().Add(time.Minute)}
	repo.bindConflict = true
	if reply, err := svc.HandleBind(ctx, ev, "222222"); err != nil || reply != qqBotBindConflictReply {
		t.Fatalf("conflict reply=%q err=%v", reply, err)
	}
}

func TestQQBotBindCodeCollisionRetry(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, _ := newQQBotTestFixture()
	repo.collideNext = true
	code, err := svc.CreateBindCode(ctx, 11)
	if err != nil {
		t.Fatalf("CreateBindCode should retry after collision: %v", err)
	}
	if repo.collisions != 1 || !isQQBotBindCode(code.Code) {
		t.Fatalf("expected one collision then success, collisions=%d code=%q", repo.collisions, code.Code)
	}
}

func TestQQBotCheckInFlow(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, audit := newQQBotTestFixture()
	repo.bindUser("OPENID_C", 55, "GROUP_1")
	repo.identities[55] = CheckInUserIdentity{Username: "alice_wang"}
	drainQQBotAudit(audit)

	ev := QQBotEvent{OpenID: "OPENID_C", GroupOpenID: "GROUP_1"}
	reply, err := svc.HandleCheckIn(ctx, ev)
	if err != nil {
		t.Fatalf("HandleCheckIn: %v", err)
	}
	if !strings.HasPrefix(reply, "【a***】") || !strings.Contains(reply, "签到成功 +50 积分") || !strings.Contains(reply, "已连续 1 天") || !strings.Contains(reply, "累计获得 50 积分") || !strings.Contains(reply, "再签 6 天可领 600 积分") {
		t.Fatalf("unexpected check-in reply: %q", reply)
	}

	entries := drainQQBotAudit(audit)
	if len(entries) != 1 || entries[0].Action != "user.checkin" || entries[0].AuthMethod != AuditAuthMethodQQBot ||
		entries[0].Path != "/api/v1/bot/qq-checkin" || entries[0].Extra["via"] != "qq_bot" {
		t.Fatalf("unexpected check-in audit: %+v", entries)
	}

	// 同日重复签到。
	reply, err = svc.HandleCheckIn(ctx, ev)
	if err != nil {
		t.Fatalf("HandleCheckIn repeat: %v", err)
	}
	if !strings.HasPrefix(reply, "【a***】") || !strings.Contains(reply, "今天已经签过啦") || !strings.Contains(reply, "已连续 1 天") {
		t.Fatalf("unexpected already-checked reply: %q", reply)
	}
	if len(drainQQBotAudit(audit)) != 0 {
		t.Fatalf("duplicate check-in must not write new audit")
	}

	// 未绑定。
	unboundReply, err := svc.HandleCheckIn(ctx, QQBotEvent{OpenID: "OPENID_UNBOUND", GroupOpenID: "GROUP_1"})
	if err != nil || unboundReply != formatQQBotBindGuide("绑定") {
		t.Fatalf("unbound reply=%q err=%v", unboundReply, err)
	}
}

func TestQQBotStatusAndBalanceFlow(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, _ := newQQBotTestFixture()
	repo.bindUser("OPENID_D", 88, "GROUP_1")
	repo.balances[88] = 12.34
	repo.identities[88] = CheckInUserIdentity{Email: "31851233208@qq.com"}

	unbound := QQBotEvent{OpenID: "OPENID_NONE", GroupOpenID: "GROUP_1"}
	if reply, err := svc.HandleBalance(ctx, unbound); err != nil || reply != formatQQBotBindGuide("绑定") {
		t.Fatalf("unbound balance reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleStatus(ctx, unbound); err != nil || reply != formatQQBotBindGuide("绑定") {
		t.Fatalf("unbound status reply=%q err=%v", reply, err)
	}

	ev := QQBotEvent{OpenID: "OPENID_D", GroupOpenID: "GROUP_1"}
	reply, err := svc.HandleBalance(ctx, ev)
	if err != nil {
		t.Fatalf("HandleBalance: %v", err)
	}
	if reply != "【3***@q***】当前账户余额：$12.34" {
		t.Fatalf("unexpected balance reply: %q", reply)
	}
	if repo.balanceQueries != 1 {
		t.Fatalf("expected one read-only balance query, got %d", repo.balanceQueries)
	}

	reply, err = svc.HandleStatus(ctx, ev)
	if err != nil {
		t.Fatalf("HandleStatus: %v", err)
	}
	if !strings.HasPrefix(reply, "【3***@q***】") {
		t.Fatalf("status reply %q missing account prefix", reply)
	}
	for _, expect := range []string{"今日未签到", "连续 0 天", "累计 0 天", "本月 0 天", "余额 $12.34", "可领"} {
		if !strings.Contains(reply, expect) {
			t.Fatalf("status reply %q missing %q", reply, expect)
		}
	}

	// 签到后状态变为今日已签到。
	if _, err := svc.HandleCheckIn(ctx, ev); err != nil {
		t.Fatalf("HandleCheckIn: %v", err)
	}
	reply, err = svc.HandleStatus(ctx, ev)
	if err != nil || !strings.Contains(reply, "今日已签到") {
		t.Fatalf("status after check-in reply=%q err=%v", reply, err)
	}
}

func TestQQBotLimitsAndDedupe(t *testing.T) {
	ctx := context.Background()
	svc, repo, settings, _ := newQQBotTestFixture()
	repo.bindUser("OPENID_E", 66, "GROUP_1")
	repo.balances[66] = 1.5

	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	// 冷却 3 秒：首条处理，立即重发静默，3 秒后恢复。
	cfg := *qqBotTestConfig()
	cfg.CooldownSeconds = 3
	cfg.MaxRequestsPerMinute = 100
	raw, _ := json.Marshal(cfg)
	settings.values[SettingKeyQQBotCheckInConfig] = string(raw)

	ev := QQBotEvent{EventID: "EV-1", OpenID: "OPENID_E", GroupOpenID: "GROUP_1"}
	if reply, err := svc.HandleBalance(ctx, ev); err != nil || reply == "" {
		t.Fatalf("first message should be processed: %q %v", reply, err)
	}
	if reply, err := svc.HandleBalance(ctx, QQBotEvent{EventID: "EV-2", OpenID: "OPENID_E", GroupOpenID: "GROUP_1"}); err != nil || reply != "" {
		t.Fatalf("cooldown message must be silent: %q %v", reply, err)
	}
	now = now.Add(3 * time.Second)
	if reply, err := svc.HandleBalance(ctx, QQBotEvent{EventID: "EV-3", OpenID: "OPENID_E", GroupOpenID: "GROUP_1"}); err != nil || reply == "" {
		t.Fatalf("message after cooldown should be processed: %q %v", reply, err)
	}

	// event_id 去重：不同 openid 相同 event_id 静默。
	dedupe, err := svc.HandleBalance(ctx, QQBotEvent{EventID: "EV-3", OpenID: "OPENID_OTHER", GroupOpenID: "GROUP_1"})
	if err != nil || dedupe != "" {
		t.Fatalf("duplicate event_id must be silent: %q %v", dedupe, err)
	}

	// 每分钟配额：冷却 0、上限 2。
	cfg.CooldownSeconds = 0
	cfg.MaxRequestsPerMinute = 2
	raw, _ = json.Marshal(cfg)
	settings.values[SettingKeyQQBotCheckInConfig] = string(raw)
	now = now.Add(time.Minute)
	repo.balanceQueries = 0
	for i := 0; i < 2; i++ {
		ev := QQBotEvent{EventID: "EV-R" + string(rune('0'+i)), OpenID: "OPENID_E", GroupOpenID: "GROUP_1"}
		if reply, err := svc.HandleBalance(ctx, ev); err != nil || reply == "" {
			t.Fatalf("request %d within quota failed: %q %v", i, reply, err)
		}
	}
	if reply, err := svc.HandleBalance(ctx, QQBotEvent{EventID: "EV-R3", OpenID: "OPENID_E", GroupOpenID: "GROUP_1"}); err != nil || reply != "" {
		t.Fatalf("over-quota request must be silent: %q %v", reply, err)
	}
	if repo.balanceQueries != 2 {
		t.Fatalf("over-quota request must not touch repository, queries=%d", repo.balanceQueries)
	}

	// 空 openid 不处理。
	if reply, err := svc.HandleBalance(ctx, QQBotEvent{EventID: "EV-X", OpenID: "  ", GroupOpenID: "GROUP_1"}); err != nil || reply != "" {
		t.Fatalf("empty openid must be silent: %q %v", reply, err)
	}
}

func TestQQBotUserSideBinding(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, _ := newQQBotTestFixture()
	repo.bindUser("OPENID_F", 100, "GROUP_1")

	binding, err := svc.GetBinding(ctx, 100)
	if err != nil || binding == nil || binding.OpenID != "OPENID_F" {
		t.Fatalf("GetBinding: %+v err=%v", binding, err)
	}
	if binding, err := svc.GetBinding(ctx, 999); err != nil || binding != nil {
		t.Fatalf("unbound user should be nil: %+v err=%v", binding, err)
	}
	removed, err := svc.UnbindByUser(ctx, 100)
	if err != nil || !removed {
		t.Fatalf("UnbindByUser: %v err=%v", removed, err)
	}
	if removed, err := svc.UnbindByUser(ctx, 100); err != nil || removed {
		t.Fatalf("second UnbindByUser should be no-op: %v err=%v", removed, err)
	}
}

// ---- 测试夹具 ----

const qqBotTestToken = "0123456789abcdef-qqbot-test"

func qqBotTestConfig() *QQBotCheckInConfig {
	return &QQBotCheckInConfig{
		Enabled:              true,
		BotToken:             qqBotTestToken,
		GroupWhitelist:       []string{"GROUP_1"},
		CooldownSeconds:      0,
		MaxRequestsPerMinute: 100,
		BindCodeTTLMinutes:   10,
	}
}

func newQQBotTestFixture() (*QQBotCheckInService, *stubQQBotRepo, *stubSettingRepo, *AuditLogService) {
	repo := newStubQQBotRepo()
	settings := newStubSettingRepo()
	raw, _ := json.Marshal(qqBotTestConfig())
	settings.values[SettingKeyQQBotCheckInConfig] = string(raw)
	audit := NewAuditLogService(nil, nil)
	checkIn := NewCheckInService(newStubCheckInRepo(), nil, nil, audit)
	checkIn.rng = func(int64) (int64, error) { return 0, nil } // 每日随机固定抽到下限 50 积分
	svc := NewQQBotCheckInService(repo, checkIn, settings, audit)
	return svc, repo, settings, audit
}

func drainQQBotAudit(audit *AuditLogService) []*AuditLog {
	if audit == nil {
		return nil
	}
	var entries []*AuditLog
	for {
		select {
		case entry := <-audit.queue:
			entries = append(entries, entry)
		default:
			return entries
		}
	}
}

type stubQQBotBindCode struct {
	userID    int64
	expiresAt time.Time
	used      bool
}

type stubQQBotRepo struct {
	bindingsByOpenID map[string]*QQBotBinding
	bindingsByUser   map[int64]*QQBotBinding
	codes            map[string]*stubQQBotBindCode
	accounts         map[string]int64 // 归一化邮箱 -> userID
	balances         map[int64]float64
	identities       map[int64]CheckInUserIdentity
	balanceQueries   int
	collideNext      bool
	collisions       int
	bindConflict     bool
}

func newStubQQBotRepo() *stubQQBotRepo {
	return &stubQQBotRepo{
		bindingsByOpenID: make(map[string]*QQBotBinding),
		bindingsByUser:   make(map[int64]*QQBotBinding),
		codes:            make(map[string]*stubQQBotBindCode),
		accounts:         make(map[string]int64),
		balances:         make(map[int64]float64),
		identities:       make(map[int64]CheckInUserIdentity),
	}
}

func (r *stubQQBotRepo) bindUser(openID string, userID int64, groupOpenID string) {
	now := time.Now()
	binding := &QQBotBinding{
		Platform:         QQBotPlatformOfficial,
		OpenID:           openID,
		UserID:           userID,
		BoundGroupOpenID: groupOpenID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	r.bindingsByOpenID[openID] = binding
	r.bindingsByUser[userID] = binding
}

func (r *stubQQBotRepo) GetBindingByUser(_ context.Context, platform string, userID int64) (*QQBotBinding, error) {
	binding := r.bindingsByUser[userID]
	if binding == nil || binding.Platform != platform {
		return nil, nil
	}
	return binding, nil
}

func (r *stubQQBotRepo) GetBindingByOpenID(_ context.Context, platform, openID string) (*QQBotBinding, error) {
	binding := r.bindingsByOpenID[openID]
	if binding == nil || binding.Platform != platform {
		return nil, nil
	}
	return binding, nil
}

func (r *stubQQBotRepo) DeleteBindingByUser(_ context.Context, platform string, userID int64) (bool, error) {
	binding := r.bindingsByUser[userID]
	if binding == nil || binding.Platform != platform {
		return false, nil
	}
	delete(r.bindingsByUser, userID)
	delete(r.bindingsByOpenID, binding.OpenID)
	return true, nil
}

func (r *stubQQBotRepo) CreateBindCode(_ context.Context, userID int64, code string, now, expiresAt time.Time) error {
	if r.collideNext {
		r.collideNext = false
		r.collisions++
		return ErrQQBotBindCodeCollision
	}
	if _, exists := r.codes[code]; exists {
		return ErrQQBotBindCodeCollision
	}
	for _, existing := range r.codes {
		if existing.userID == userID && !existing.used {
			existing.used = true
		}
	}
	for c, existing := range r.codes {
		if !existing.used && existing.expiresAt.Before(now) {
			delete(r.codes, c)
		}
	}
	r.codes[code] = &stubQQBotBindCode{userID: userID, expiresAt: expiresAt}
	return nil
}

func (r *stubQQBotRepo) BindByCode(_ context.Context, platform, code, openID, groupOpenID string, now time.Time) (int64, bool, error) {
	if r.bindConflict {
		return 0, false, ErrQQBotBindConflict
	}
	entry, ok := r.codes[code]
	if !ok || entry.used || !entry.expiresAt.After(now) {
		return 0, false, nil
	}
	if existing := r.bindingsByOpenID[openID]; existing != nil {
		delete(r.bindingsByUser, existing.UserID)
		delete(r.bindingsByOpenID, openID)
	}
	if existing := r.bindingsByUser[entry.userID]; existing != nil {
		delete(r.bindingsByOpenID, existing.OpenID)
		delete(r.bindingsByUser, existing.UserID)
	}
	entry.used = true
	r.bindUser(openID, entry.userID, groupOpenID)
	return entry.userID, true, nil
}

func (r *stubQQBotRepo) BindByAccount(_ context.Context, platform, email, openID, groupOpenID string, _ time.Time) (int64, bool, error) {
	if r.bindConflict {
		return 0, false, ErrQQBotBindConflict
	}
	userID, ok := r.accounts[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return 0, false, nil
	}
	if existing := r.bindingsByOpenID[openID]; existing != nil {
		delete(r.bindingsByUser, existing.UserID)
		delete(r.bindingsByOpenID, openID)
	}
	if existing := r.bindingsByUser[userID]; existing != nil {
		delete(r.bindingsByOpenID, existing.OpenID)
		delete(r.bindingsByUser, existing.UserID)
	}
	r.bindUser(openID, userID, groupOpenID)
	return userID, true, nil
}

func (r *stubQQBotRepo) GetUserIdentity(_ context.Context, userID int64) (CheckInUserIdentity, error) {
	return r.identities[userID], nil
}

func (r *stubQQBotRepo) GetUserBalance(_ context.Context, userID int64) (float64, error) {
	r.balanceQueries++
	balance, ok := r.balances[userID]
	if !ok {
		return 0, nil
	}
	return balance, nil
}

func TestQQBotReplyTemplatesConfig(t *testing.T) {
	ctx := context.Background()
	svc, repo, settings, _ := newQQBotTestFixture()
	repo.bindUser("OPENID_R", 91, "GROUP_1")
	repo.balances[91] = 12.34
	repo.identities[91] = CheckInUserIdentity{Username: "alice_wang"}

	// 未配置 replies 时默认模板生效，视图返回完整默认文案。
	cfg, err := svc.GetConfig(ctx)
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfg.Replies != DefaultQQBotReplyTemplates() {
		t.Fatalf("default replies mismatch: %+v", cfg.Replies)
	}
	if view := BuildQQBotCheckInConfigView(cfg); view.Replies != DefaultQQBotReplyTemplates() {
		t.Fatalf("view replies mismatch: %+v", view.Replies)
	}

	// 自定义回复模板与占位符。
	custom := *qqBotTestConfig()
	custom.Triggers = DefaultQQBotTriggerWords()
	custom.Triggers.CheckIn = []string{"打卡", "签到"}
	custom.Replies = QQBotReplyTemplates{
		BindGuide:         "请先绑定[{prefix}]",
		BindUsage:         "用法[{prefix}]",
		BindInvalid:       "码错[{prefix}]",
		BindSuccess:       "绑定完成[{checkin_trigger}]",
		BindConflict:      "冲突了",
		CheckInSuccess:    "成功{points}/{streak}/{points_earned}/{month_points}/{next_hint}",
		CheckInAlready:    "重复{streak}",
		Status:            "状态{state}|{streak}|{total_days}|{month_days}|{next_hint}|{points_balance}|{balance}",
		Balance:           "余额[{balance}]",
		UnbindSuccess:     "解绑完成",
		UnbindNotFound:    "未绑定",
		NextMilestoneHint: "还差{days_to_next}天得{next_points}",
		AllUnlockedHint:   "全解锁",
	}
	updated, err := svc.UpdateConfig(ctx, &custom)
	if err != nil {
		t.Fatalf("UpdateConfig custom replies: %v", err)
	}
	if updated.Replies != custom.Replies {
		t.Fatalf("updated replies mismatch: %+v", updated.Replies)
	}
	reloaded, err := svc.GetConfig(ctx)
	if err != nil || reloaded.Replies != custom.Replies {
		t.Fatalf("reloaded replies mismatch: %+v err=%v", reloaded.Replies, err)
	}

	ev := QQBotEvent{OpenID: "OPENID_R", GroupOpenID: "GROUP_1"}
	if reply, err := svc.HandleCheckIn(ctx, QQBotEvent{OpenID: "OPENID_NONE", GroupOpenID: "GROUP_1"}); err != nil || reply != "请先绑定[绑定]" {
		t.Fatalf("unbound guide reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleBind(ctx, ev, "12ab"); err != nil || reply != "用法[绑定]" {
		t.Fatalf("bind usage reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleBind(ctx, ev, "000000"); err != nil || reply != "码错[绑定]" {
		t.Fatalf("bind invalid reply=%q err=%v", reply, err)
	}
	// 91 号用户已绑定，先解绑再重新绑定以覆盖成功文案。
	if reply, err := svc.HandleUnbind(ctx, ev); err != nil || reply != "【a***】解绑完成" {
		t.Fatalf("unbind reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleUnbind(ctx, ev); err != nil || reply != "未绑定" {
		t.Fatalf("repeat unbind reply=%q err=%v", reply, err)
	}
	code, err := svc.CreateBindCode(ctx, 91)
	if err != nil {
		t.Fatalf("CreateBindCode: %v", err)
	}
	if reply, err := svc.HandleBind(ctx, ev, code.Code); err != nil || reply != "【a***】绑定完成[打卡]" {
		t.Fatalf("bind success reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleCheckIn(ctx, ev); err != nil || reply != "【a***】成功50/1/50/50/还差6天得600" {
		t.Fatalf("checkin success reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleCheckIn(ctx, ev); err != nil || reply != "【a***】重复1" {
		t.Fatalf("checkin repeat reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleStatus(ctx, ev); err != nil || reply != "【a***】状态已签到|1|1|1|还差6天得600|50|12.34" {
		t.Fatalf("status reply=%q err=%v", reply, err)
	}
	if reply, err := svc.HandleBalance(ctx, ev); err != nil || reply != "【a***】余额[12.34]" {
		t.Fatalf("balance reply=%q err=%v", reply, err)
	}
	// 冲突文案。
	custom.Replies.BindConflict = "冲突了"
	repo.bindConflict = true
	repo.bindingsByOpenID = map[string]*QQBotBinding{}
	repo.bindingsByUser = map[int64]*QQBotBinding{}
	if reply, err := svc.HandleBind(ctx, ev, "123456"); err != nil || reply != "冲突了" {
		t.Fatalf("bind conflict reply=%q err=%v", reply, err)
	}
	repo.bindConflict = false

	// 留空字段回落默认模板。
	empty := *qqBotTestConfig()
	empty.Replies = QQBotReplyTemplates{}
	normalized, err := svc.UpdateConfig(ctx, &empty)
	if err != nil || normalized.Replies != DefaultQQBotReplyTemplates() {
		t.Fatalf("empty replies should fall back to defaults: %+v err=%v", normalized, err)
	}

	// 过长模板被拒绝。
	tooLong := *qqBotTestConfig()
	tooLong.Replies = DefaultQQBotReplyTemplates()
	tooLong.Replies.Balance = strings.Repeat("长", qqBotMaxReplyTemplateLength+1)
	if _, err := svc.UpdateConfig(ctx, &tooLong); err == nil {
		t.Fatalf("too long reply template should be rejected")
	}

	// 旧 JSON（无 replies）读取回落默认模板。
	settings.values[SettingKeyQQBotCheckInConfig] = `{"enabled":true,"bot_token":"` + qqBotTestToken + `","group_whitelist":["GROUP_1"],"cooldown_seconds":0,"max_requests_per_minute":100,"bind_code_ttl_minutes":10}`
	legacy, err := svc.GetConfig(ctx)
	if err != nil || legacy.Replies != DefaultQQBotReplyTemplates() {
		t.Fatalf("legacy config should default replies: %+v err=%v", legacy.Replies, err)
	}
}

func TestQQBotReplyTemplateRenderOnce(t *testing.T) {
	got := renderQQBotTemplate("A{prefix}B{balance}", map[string]string{"prefix": "【{balance}】", "balance": "9"})
	if got != "A【{balance}】B9" {
		t.Fatalf("render should be single pass, got %q", got)
	}
}

func TestQQBotReplyNameFallback(t *testing.T) {
	if got := qqBotReplyName(CheckInUserIdentity{Username: "zhongyijun", Email: "31851233208@qq.com"}, 7); got != "z***" {
		t.Fatalf("username priority = %q", got)
	}
	if got := qqBotReplyName(CheckInUserIdentity{Email: "31851233208@qq.com"}, 7); got != "3***@q***" {
		t.Fatalf("email fallback = %q", got)
	}
	if got := qqBotReplyName(CheckInUserIdentity{}, 7); got != "用户***" {
		t.Fatalf("id fallback = %q", got)
	}
}
