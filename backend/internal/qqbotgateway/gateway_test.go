package qqbotgateway

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNormalizeContentAndParseCommand(t *testing.T) {
	cases := []struct {
		raw        string
		wantOK     bool
		wantAction string
		wantCode   string
	}{
		{"签到", true, ActionCheckIn, ""},
		{" @机器人\u3000签到！ ", true, ActionCheckIn, ""},
		{"<@!123456> 签到。", true, ActionCheckIn, ""},
		{"查询", true, ActionStatus, ""},
		{"我的签到", true, ActionStatus, ""},
		{"余额", true, ActionBalance, ""},
		{"查询余额", true, ActionBalance, ""},
		{"解绑", true, ActionUnbind, ""},
		{"绑定 123456", true, ActionBind, "123456"},
		{"绑定123456", true, ActionBind, "123456"},
		{"<@123456>  绑定   123456 ", true, ActionBind, "123456"},
		{"绑定", true, ActionBind, ""},
		{"绑定 abc", true, ActionBind, "abc"},
		{"你好", false, "", ""},
		{"", false, "", ""},
		{"   <@123456>  ", false, "", ""},
		{"签到吗", false, "", ""},
		{"帮我签到吧", false, "", ""},
	}
	for _, tc := range cases {
		cmd, ok := ParseCommand(tc.raw)
		if ok != tc.wantOK {
			t.Fatalf("ParseCommand(%q) ok=%v want %v", tc.raw, ok, tc.wantOK)
		}
		if !ok {
			continue
		}
		if cmd.Action != tc.wantAction || cmd.Code != tc.wantCode {
			t.Fatalf("ParseCommand(%q)=%+v want action=%s code=%q", tc.raw, cmd, tc.wantAction, tc.wantCode)
		}
	}
}

func TestResolveOpenID(t *testing.T) {
	if got := (Author{ID: "id", MemberOpenID: "member"}).ResolveOpenID(); got != "id" {
		t.Fatalf("expected id priority, got %q", got)
	}
	if got := (Author{MemberOpenID: " member "}).ResolveOpenID(); got != "member" {
		t.Fatalf("expected member_openid fallback, got %q", got)
	}
	if got := (Author{UnionOpenID: "union"}).ResolveOpenID(); got != "union" {
		t.Fatalf("expected union_openid fallback, got %q", got)
	}
	if got := (Author{}).ResolveOpenID(); got != "" {
		t.Fatalf("expected empty openid, got %q", got)
	}
}

func TestDedupeCache(t *testing.T) {
	cache := newDedupeCache(time.Minute, 2)
	now := time.Now()
	if cache.Seen("m1", now) {
		t.Fatalf("first seen should be false")
	}
	if !cache.Seen("m1", now.Add(seconds(10))) {
		t.Fatalf("duplicate within ttl should be true")
	}
	if cache.Seen("m1", now.Add(2*time.Minute)) {
		t.Fatalf("expired key should be treated as new")
	}
	if cache.Seen("", now) {
		t.Fatalf("empty key must never dedupe")
	}
	// 容量上限时重置，不无限增长。
	cache.Seen("a", now)
	cache.Seen("b", now)
	cache.Seen("c", now)
	cache.mu.Lock()
	size := len(cache.seen)
	cache.mu.Unlock()
	if size > 2 {
		t.Fatalf("dedupe cache exceeded max: %d", size)
	}
}

func seconds(n int) time.Duration { return time.Duration(n) * time.Second }

func TestConfigValidation(t *testing.T) {
	t.Setenv("QQBOT_APP_ID", "")
	t.Setenv("QQBOT_APP_SECRET", "")
	t.Setenv("QQBOT_API_BASE_URL", "")
	t.Setenv("QQBOT_BOT_TOKEN", "")
	if _, err := LoadConfigFromEnv(); err == nil || !strings.Contains(err.Error(), "QQBOT_APP_ID") {
		t.Fatalf("expected missing env error, got %v", err)
	}

	t.Setenv("QQBOT_APP_ID", "appid")
	t.Setenv("QQBOT_APP_SECRET", "secret")
	t.Setenv("QQBOT_API_BASE_URL", "http://127.0.0.1:8080/")
	t.Setenv("QQBOT_BOT_TOKEN", "bot-token")
	t.Setenv("QQBOT_ALLOWED_GROUP_IDS", " G1 , G2,,G1 ")
	t.Setenv("QQBOT_LOG_LEVEL", "debug")
	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("LoadConfigFromEnv: %v", err)
	}
	if cfg.APIBaseURL != "http://127.0.0.1:8080" || cfg.QQAPIBase != DefaultQQAPIBase || cfg.QQTokenURL != DefaultQQTokenURL {
		t.Fatalf("unexpected config defaults: %+v", cfg)
	}
	if len(cfg.AllowedGroupIDs) != 2 || !cfg.IsGroupAllowed("G1") || cfg.IsGroupAllowed("G3") {
		t.Fatalf("unexpected group whitelist: %+v", cfg.AllowedGroupIDs)
	}
	if cfg.HTTPTimeout != defaultHTTPTimeout || cfg.LogLevel != "debug" {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	cfg2 := Config{AppID: "a", AppSecret: "b", APIBaseURL: "ftp://x", BotToken: "t"}
	if err := cfg2.Validate(); err == nil {
		t.Fatalf("expected invalid api base url error")
	}
}

func TestBackendClientSend(t *testing.T) {
	var (
		gotPath, gotToken, gotContentType string
		gotBody                           map[string]any
		callCount                         int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Bot-Token")
		gotContentType = r.Header.Get("Content-Type")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"code":0,"data":{"reply":"签到成功"}}`))
	}))
	defer server.Close()

	client := NewBackendClient(Config{APIBaseURL: server.URL, BotToken: "test-token", HTTPTimeout: 2 * time.Second})
	reply, err := client.Send(context.Background(), Command{Action: ActionBind, Code: "123456"}, "m1", "openid-1", "G1")
	if err != nil || reply != "签到成功" {
		t.Fatalf("Send: reply=%q err=%v", reply, err)
	}
	if gotPath != "/api/v1/bot/qq-checkin/bind" || gotToken != "test-token" || gotContentType != "application/json" {
		t.Fatalf("unexpected request: path=%q token=%q ct=%q", gotPath, gotToken, gotContentType)
	}
	if gotBody["event_id"] != "m1" || gotBody["openid"] != "openid-1" || gotBody["group_openid"] != "G1" || gotBody["code"] != "123456" {
		t.Fatalf("unexpected body: %+v", gotBody)
	}

	// 非 bind 动作不携带 code 字段。
	callCount = 0
	gotBody = nil
	if _, err := client.Send(context.Background(), Command{Action: ActionBalance}, "m2", "o2", "G1"); err != nil {
		t.Fatalf("Send balance: %v", err)
	}
	if gotPath != "/api/v1/bot/qq-checkin/balance" || callCount != 1 {
		t.Fatalf("unexpected balance call path=%q count=%d", gotPath, callCount)
	}
	if _, hasCode := gotBody["code"]; hasCode {
		t.Fatalf("non-bind action must omit code: %+v", gotBody)
	}

	// 非 200 返回错误。
	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":401,"message":"invalid bot token"}`))
	}))
	defer errServer.Close()
	errClient := NewBackendClient(Config{APIBaseURL: errServer.URL, BotToken: "bad", HTTPTimeout: time.Second})
	if _, err := errClient.Send(context.Background(), Command{Action: ActionCheckIn}, "m3", "o3", "G1"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected HTTP 401 error, got %v", err)
	}
}

func TestQQClientTokenGatewayAndReply(t *testing.T) {
	var (
		mu            sync.Mutex
		tokenCalls    int
		replyAuth     string
		replyBody     map[string]any
		gatewayCalled bool
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/app/getAppAccessToken":
			tokenCalls++
			if r.Method != http.MethodPost {
				t.Errorf("token endpoint must be POST, got %s", r.Method)
			}
			_, _ = w.Write([]byte(`{"access_token":"tok-1","expires_in":"7200"}`))
		case "/gateway":
			gatewayCalled = true
			if r.Header.Get("Authorization") != "QQBot tok-1" {
				t.Errorf("unexpected gateway auth: %q", r.Header.Get("Authorization"))
			}
			_, _ = w.Write([]byte(`{"url":"wss://example.test/ws"}`))
		case "/v2/groups/G1/messages":
			replyAuth = r.Header.Get("Authorization")
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &replyBody)
			_, _ = w.Write([]byte(`{"id":"reply-1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cfg := Config{
		AppID: "a", AppSecret: "b", BotToken: "t",
		APIBaseURL:  "http://127.0.0.1:1",
		QQAPIBase:   server.URL,
		QQTokenURL:  server.URL + "/app/getAppAccessToken",
		HTTPTimeout: 2 * time.Second,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	client := NewQQClient(cfg)
	ws, err := client.GatewayURL(context.Background())
	if err != nil || ws != "wss://example.test/ws" || !gatewayCalled {
		t.Fatalf("GatewayURL: ws=%q err=%v called=%v", ws, err, gatewayCalled)
	}
	if err := client.ReplyGroupMessage(context.Background(), "G1", "msg-1", "回复内容"); err != nil {
		t.Fatalf("ReplyGroupMessage: %v", err)
	}
	if replyAuth != "QQBot tok-1" {
		t.Fatalf("unexpected reply auth: %q", replyAuth)
	}
	if replyBody["msg_id"] != "msg-1" || replyBody["msg_content"] != nil || replyBody["content"] != "回复内容" {
		t.Fatalf("unexpected reply body: %+v", replyBody)
	}
	if int(replyBody["msg_seq"].(float64)) != 1 || int(replyBody["msg_type"].(float64)) != 0 {
		t.Fatalf("unexpected msg_seq/msg_type: %+v", replyBody)
	}
	if tokenCalls != 1 {
		t.Fatalf("access token should be cached, calls=%d", tokenCalls)
	}
}

func TestGatewayHandleGroupMessage(t *testing.T) {
	var (
		mu            sync.Mutex
		backendPaths  []string
		backendBodies []map[string]any
		replyMsgs     []map[string]any
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/app/getAppAccessToken":
			_, _ = w.Write([]byte(`{"access_token":"tok-1","expires_in":7200}`))
		case strings.HasPrefix(r.URL.Path, "/api/v1/bot/qq-checkin/"):
			backendPaths = append(backendPaths, r.URL.Path)
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			backendBodies = append(backendBodies, body)
			_, _ = w.Write([]byte(`{"code":0,"data":{"reply":"ok-reply"}}`))
		case r.URL.Path == "/v2/groups/G1/messages":
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			replyMsgs = append(replyMsgs, body)
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cfg := Config{
		AppID: "a", AppSecret: "b", BotToken: "bot-token",
		APIBaseURL:  server.URL,
		QQAPIBase:   server.URL,
		QQTokenURL:  server.URL + "/app/getAppAccessToken",
		HTTPTimeout: 2 * time.Second,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	gw := NewGateway(cfg, logger)

	ctx := context.Background()
	gw.handleGroupMessage(ctx, groupMessageEvent{
		ID: "m1", Content: "<@!bot> 签到", GroupOpenID: "G1",
		Author: Author{ID: "openid-1"},
	})
	if len(backendPaths) != 1 || backendPaths[0] != "/api/v1/bot/qq-checkin/checkin" {
		t.Fatalf("unexpected backend calls: %v", backendPaths)
	}
	if backendBodies[0]["event_id"] != "m1" || backendBodies[0]["openid"] != "openid-1" || backendBodies[0]["group_openid"] != "G1" {
		t.Fatalf("unexpected backend body: %+v", backendBodies[0])
	}
	if len(replyMsgs) != 1 || replyMsgs[0]["msg_id"] != "m1" || replyMsgs[0]["content"] != "ok-reply" {
		t.Fatalf("unexpected reply messages: %+v", replyMsgs)
	}

	// 重复消息去重，不再次调用后端。
	gw.handleGroupMessage(ctx, groupMessageEvent{
		ID: "m1", Content: "签到", GroupOpenID: "G1", Author: Author{ID: "openid-1"},
	})
	// 未识别文本忽略。
	gw.handleGroupMessage(ctx, groupMessageEvent{
		ID: "m2", Content: "今天天气不错", GroupOpenID: "G1", Author: Author{ID: "openid-1"},
	})
	// 绑定命令携带 code。
	gw.handleGroupMessage(ctx, groupMessageEvent{
		ID: "m3", Content: "绑定 123456", GroupOpenID: "G1", Author: Author{MemberOpenID: "member-2"},
	})
	if len(backendPaths) != 2 || backendPaths[1] != "/api/v1/bot/qq-checkin/bind" {
		t.Fatalf("unexpected backend calls after ignore/dedupe: %v", backendPaths)
	}
	if backendBodies[1]["code"] != "123456" || backendBodies[1]["openid"] != "member-2" {
		t.Fatalf("unexpected bind body: %+v", backendBodies[1])
	}
}

func TestParseCommandWithTriggers(t *testing.T) {
	triggers := TriggerWords{
		CheckIn:    []string{"打卡", "签到"},
		Status:     []string{"状态"},
		Balance:    []string{"钱"},
		Unbind:     []string{"取消绑定"},
		BindGuide:  []string{"怎么绑定", "绑定教程"},
		BindPrefix: "关联",
	}
	cases := []struct {
		raw        string
		wantOK     bool
		wantAction string
		wantCode   string
	}{
		{"打卡", true, ActionCheckIn, ""},
		{"<@!bot> 打卡！", true, ActionCheckIn, ""},
		{"签到", true, ActionCheckIn, ""},
		{"状态", true, ActionStatus, ""},
		{"钱", true, ActionBalance, ""},
		{"取消绑定", true, ActionUnbind, ""},
		{"怎么绑定", true, ActionBind, ""},
		{"绑定教程！", true, ActionBind, ""},
		{"关联 123456", true, ActionBind, "123456"},
		{"关联123456", true, ActionBind, "123456"},
		{"查询", false, "", ""},        // 旧默认词已不在配置中
		{"绑定 123456", false, "", ""}, // 绑定前缀已改且未配「绑定」引导词
	}
	for _, tc := range cases {
		cmd, ok := ParseCommandWithTriggers(tc.raw, triggers)
		if ok != tc.wantOK {
			t.Fatalf("ParseCommandWithTriggers(%q) ok=%v want %v", tc.raw, ok, tc.wantOK)
		}
		if !ok {
			continue
		}
		if cmd.Action != tc.wantAction || cmd.Code != tc.wantCode {
			t.Fatalf("ParseCommandWithTriggers(%q)=%+v want action=%s code=%q", tc.raw, cmd, tc.wantAction, tc.wantCode)
		}
	}
	// 空触发词配置回落默认值。
	if cmd, ok := ParseCommandWithTriggers("签到", TriggerWords{}); !ok || cmd.Action != ActionCheckIn {
		t.Fatalf("empty triggers should fall back to defaults: %+v ok=%v", cmd, ok)
	}
	// 默认触发词下，绑定/怎么绑定等词命中绑定引导（code 为空）。
	for _, raw := range []string{"绑定", "怎么绑定", "绑定教程"} {
		if cmd, ok := ParseCommandWithTriggers(raw, DefaultTriggerWords()); !ok || cmd.Action != ActionBind || cmd.Code != "" {
			t.Fatalf("default bind guide trigger %q unexpected: %+v ok=%v", raw, cmd, ok)
		}
	}
	if cmd, ok := ParseCommandWithTriggers("<@!bot> 绑定 123456", DefaultTriggerWords()); !ok || cmd.Action != ActionBind || cmd.Code != "123456" {
		t.Fatalf("bind code parsing via prefix failed: %+v ok=%v", cmd, ok)
	}
}

func TestBackendClientFetchTriggers(t *testing.T) {
	var (
		gotPath  string
		gotToken string
		status   = http.StatusOK
		body     = `{"code":0,"data":{"triggers":{"checkin":["打卡"],"status":["状态"],"balance":["钱"],"unbind":["取消绑定"],"bind_prefix":"关联"}}}`
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.Method + " " + r.URL.Path
		gotToken = r.Header.Get("X-Bot-Token")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := NewBackendClient(Config{APIBaseURL: server.URL, BotToken: "bot-token", HTTPTimeout: 2 * time.Second})
	triggers, err := client.FetchTriggers(context.Background())
	if err != nil {
		t.Fatalf("FetchTriggers: %v", err)
	}
	if gotPath != "GET /api/v1/bot/qq-checkin/commands" || gotToken != "bot-token" {
		t.Fatalf("unexpected request: %s token=%q", gotPath, gotToken)
	}
	if triggers.BindPrefix != "关联" || len(triggers.CheckIn) != 1 || triggers.CheckIn[0] != "打卡" || triggers.Balance[0] != "钱" {
		t.Fatalf("unexpected triggers: %+v", triggers)
	}

	// 空触发词响应回落默认值。
	body = `{"code":0,"data":{"triggers":{}}}`
	triggers, err = client.FetchTriggers(context.Background())
	if err != nil || triggers.BindPrefix != "绑定" || len(triggers.CheckIn) != 1 || triggers.CheckIn[0] != "签到" {
		t.Fatalf("empty triggers should fall back to defaults: %+v err=%v", triggers, err)
	}

	// 非 200 返回错误（网关沿用旧配置）。
	status = http.StatusUnauthorized
	body = `{"code":401,"message":"invalid bot token"}`
	if _, err := client.FetchTriggers(context.Background()); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected HTTP 401 error, got %v", err)
	}
}

func TestGatewayRefreshTriggersAndRouting(t *testing.T) {
	var (
		mu           sync.Mutex
		backendPaths []string
		commandsHits int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/app/getAppAccessToken":
			_, _ = w.Write([]byte(`{"access_token":"tok-1","expires_in":7200}`))
		case r.URL.Path == "/api/v1/bot/qq-checkin/commands":
			commandsHits++
			if r.Header.Get("X-Bot-Token") != "bot-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"triggers":{"checkin":["打卡"],"status":["状态"],"balance":["钱"],"unbind":["取消绑定"],"bind_guide":["怎么绑定","绑定"],"bind_prefix":"关联"}}}`))
		case strings.HasPrefix(r.URL.Path, "/api/v1/bot/qq-checkin/"):
			backendPaths = append(backendPaths, r.URL.Path)
			_, _ = w.Write([]byte(`{"code":0,"data":{"reply":"ok-reply"}}`))
		case r.URL.Path == "/v2/groups/G1/messages":
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cfg := Config{
		AppID: "a", AppSecret: "b", BotToken: "bot-token",
		APIBaseURL:  server.URL,
		QQAPIBase:   server.URL,
		QQTokenURL:  server.URL + "/app/getAppAccessToken",
		HTTPTimeout: 2 * time.Second,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	gw := NewGateway(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	gw.refreshTriggers(ctx)
	if commandsHits != 1 || gw.triggersSnapshot().CheckIn[0] != "打卡" {
		t.Fatalf("triggers not refreshed: hits=%d triggers=%+v", commandsHits, gw.triggersSnapshot())
	}

	// 自定义触发词生效：打卡 → checkin。
	gw.handleGroupMessage(ctx, groupMessageEvent{ID: "m1", Content: "打卡", GroupOpenID: "G1", Author: Author{ID: "o1"}})
	// 旧默认词不再触发。
	gw.handleGroupMessage(ctx, groupMessageEvent{ID: "m2", Content: "签到", GroupOpenID: "G1", Author: Author{ID: "o1"}})
	if len(backendPaths) != 1 || backendPaths[0] != "/api/v1/bot/qq-checkin/checkin" {
		t.Fatalf("custom trigger routing failed: %v", backendPaths)
	}

	// 拉取失败时沿用当前触发词，不中断服务。
	gw.backend = NewBackendClient(Config{APIBaseURL: "http://127.0.0.1:1", BotToken: "bot-token", HTTPTimeout: 300 * time.Millisecond})
	gw.refreshTriggers(ctx)
	if gw.triggersSnapshot().CheckIn[0] != "打卡" {
		t.Fatalf("refresh failure must keep existing triggers: %+v", gw.triggersSnapshot())
	}
}

func TestGatewayGroupWhitelistAndResolveOpenID(t *testing.T) {
	cfg := Config{
		AppID: "a", AppSecret: "b", BotToken: "t", APIBaseURL: "http://127.0.0.1:1",
		QQAPIBase: "http://127.0.0.1:1", QQTokenURL: "http://127.0.0.1:1/token", HTTPTimeout: time.Second,
		AllowedGroupIDs: map[string]struct{}{"G1": {}},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if !cfg.IsGroupAllowed("G1") || cfg.IsGroupAllowed("G2") {
		t.Fatalf("group whitelist not enforced")
	}
}
