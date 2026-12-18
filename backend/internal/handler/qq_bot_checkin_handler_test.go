//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const testQQBotToken = "0123456789abcdef-qqbot-test"

type handlerSettingRepo struct {
	values map[string]string
}

func newHandlerSettingRepo() *handlerSettingRepo {
	return &handlerSettingRepo{values: make(map[string]string)}
}

func (r *handlerSettingRepo) Get(_ context.Context, key string) (*service.Setting, error) {
	value, ok := r.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: value}, nil
}

func (r *handlerSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}

func (r *handlerSettingRepo) Set(_ context.Context, key, value string) error {
	r.values[key] = value
	return nil
}

func (r *handlerSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	result := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

func (r *handlerSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *handlerSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	return r.values, nil
}

func (r *handlerSettingRepo) Delete(_ context.Context, key string) error {
	delete(r.values, key)
	return nil
}

type handlerQQBotRepo struct{}

func (r *handlerQQBotRepo) GetBindingByUser(context.Context, string, int64) (*service.QQBotBinding, error) {
	return nil, nil
}
func (r *handlerQQBotRepo) GetBindingByOpenID(context.Context, string, string) (*service.QQBotBinding, error) {
	return nil, nil
}
func (r *handlerQQBotRepo) DeleteBindingByUser(context.Context, string, int64) (bool, error) {
	return false, nil
}
func (r *handlerQQBotRepo) BindByAccount(context.Context, string, string, string, string, time.Time) (int64, bool, error) {
	return 0, false, nil
}
func (r *handlerQQBotRepo) BindByCode(context.Context, string, string, string, string, time.Time) (int64, bool, error) {
	return 0, false, nil
}
func (r *handlerQQBotRepo) CreateBindCode(context.Context, int64, string, time.Time, time.Time) error {
	return nil
}
func (r *handlerQQBotRepo) GetUserBalance(context.Context, int64) (float64, error) {
	return 0, nil
}
func (r *handlerQQBotRepo) GetUserIdentity(context.Context, int64) (service.CheckInUserIdentity, error) {
	return service.CheckInUserIdentity{}, nil
}

func newQQBotHandlerFixture(t *testing.T, configure func(cfg *service.QQBotCheckInConfig)) (*QQBotCheckInHandler, *handlerSettingRepo) {
	t.Helper()
	settings := newHandlerSettingRepo()
	cfg := &service.QQBotCheckInConfig{
		Enabled:              true,
		BotToken:             testQQBotToken,
		GroupWhitelist:       []string{"GROUP_1"},
		CooldownSeconds:      0,
		MaxRequestsPerMinute: 20,
		BindCodeTTLMinutes:   10,
	}
	if configure != nil {
		configure(cfg)
	}
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	settings.values[service.SettingKeyQQBotCheckInConfig] = string(raw)
	svc := service.NewQQBotCheckInService(&handlerQQBotRepo{}, nil, settings, nil)
	return NewQQBotCheckInHandler(svc), settings
}

func doQQBotRequest(h gin.HandlerFunc, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	for key, value := range headers {
		c.Request.Header.Set(key, value)
	}
	if body != "" {
		c.Request.Header.Set("Content-Type", "application/json")
	}
	h(c)
	return recorder
}

func TestQQBotUserEndpointsRequireJWT(t *testing.T) {
	h := &QQBotCheckInHandler{} // 未注入 AuthSubject，必须在触达 service 前返回 401
	for _, tc := range []struct {
		name   string
		method string
		path   string
		fn     gin.HandlerFunc
	}{
		{"bind-code", http.MethodPost, "/api/v1/check-in/qq/bind-code", h.CreateBindCode},
		{"get-binding", http.MethodGet, "/api/v1/check-in/qq/binding", h.GetBinding},
		{"unbind", http.MethodDelete, "/api/v1/check-in/qq/binding", h.Unbind},
	} {
		recorder := doQQBotRequest(tc.fn, tc.method, tc.path, "", nil)
		require.Equal(t, http.StatusUnauthorized, recorder.Code, tc.name)
	}
}

func TestQQBotBotEndpointsAuthAndScope(t *testing.T) {
	validBody := `{"event_id":"EV-1","openid":"OPENID_A","group_openid":"GROUP_1"}`

	// 无令牌 / 错误令牌 → 401。
	h, _ := newQQBotHandlerFixture(t, nil)
	for _, token := range []string{"", "wrong-token-000000"} {
		headers := map[string]string{}
		if token != "" {
			headers["X-Bot-Token"] = token
		}
		recorder := doQQBotRequest(h.BotCheckIn, http.MethodPost, "/api/v1/bot/qq-checkin/checkin", validBody, headers)
		require.Equal(t, http.StatusUnauthorized, recorder.Code, "token=%q", token)
	}

	// 未开启 → 403；群不在白名单 → 403。
	disabledHandler, _ := newQQBotHandlerFixture(t, func(cfg *service.QQBotCheckInConfig) { cfg.Enabled = false })
	recorder := doQQBotRequest(disabledHandler.BotBalance, http.MethodPost, "/api/v1/bot/qq-checkin/balance", validBody,
		map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusForbidden, recorder.Code)

	recorder = doQQBotRequest(h.BotBalance, http.MethodPost, "/api/v1/bot/qq-checkin/balance",
		`{"event_id":"EV-1","openid":"OPENID_A","group_openid":"GROUP_OTHER"}`,
		map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusForbidden, recorder.Code)

	// 严格 JSON：传入 user_id 等未知字段 → 400，防止越权查询其他账号。
	recorder = doQQBotRequest(h.BotBalance, http.MethodPost, "/api/v1/bot/qq-checkin/balance",
		`{"event_id":"EV-1","openid":"OPENID_A","group_openid":"GROUP_1","user_id":1}`,
		map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusBadRequest, recorder.Code)

	// 缺少 openid → 400。
	recorder = doQQBotRequest(h.BotBalance, http.MethodPost, "/api/v1/bot/qq-checkin/balance",
		`{"event_id":"EV-1","openid":"  ","group_openid":"GROUP_1"}`,
		map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusBadRequest, recorder.Code)

	// 非法 JSON / 超大请求体。
	recorder = doQQBotRequest(h.BotBalance, http.MethodPost, "/api/v1/bot/qq-checkin/balance", "{bad",
		map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusBadRequest, recorder.Code)

	oversized := `{"event_id":"` + strings.Repeat("a", qqBotRequestBodyLimit+100) + `","openid":"OPENID_A","group_openid":"GROUP_1"}`
	recorder = doQQBotRequest(h.BotBalance, http.MethodPost, "/api/v1/bot/qq-checkin/balance", oversized,
		map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}

func TestQQBotBotResponsesOnlyExposeReply(t *testing.T) {
	h, _ := newQQBotHandlerFixture(t, nil)
	cases := []struct {
		name string
		path string
		body string
		fn   gin.HandlerFunc
		want string
	}{
		{"checkin", "/api/v1/bot/qq-checkin/checkin", `{"event_id":"E1","openid":"O1","group_openid":"GROUP_1"}`, h.BotCheckIn, serviceBindGuideReplyForTest()},
		{"status", "/api/v1/bot/qq-checkin/status", `{"event_id":"E2","openid":"O2","group_openid":"GROUP_1"}`, h.BotStatus, serviceBindGuideReplyForTest()},
		{"balance", "/api/v1/bot/qq-checkin/balance", `{"event_id":"E3","openid":"O3","group_openid":"GROUP_1"}`, h.BotBalance, serviceBindGuideReplyForTest()},
		{"unbind", "/api/v1/bot/qq-checkin/unbind", `{"event_id":"E4","openid":"O4","group_openid":"GROUP_1"}`, h.BotUnbind, "当前 QQ 尚未绑定账号"},
		{"bind", "/api/v1/bot/qq-checkin/bind", `{"event_id":"E5","openid":"O5","group_openid":"GROUP_1","code":"123456"}`, h.BotBind, "绑定码无效或已过期，请到 sub2api 签到中心 →「QQ 群签到」重新生成绑定码，再在本群发送「绑定 你的6位绑定码」（例如：绑定 123456）。"},
	}
	for _, tc := range cases {
		recorder := doQQBotRequest(tc.fn, http.MethodPost, tc.path, tc.body, map[string]string{"X-Bot-Token": testQQBotToken})
		require.Equal(t, http.StatusOK, recorder.Code, tc.name)
		var envelope struct {
			Code int                        `json:"code"`
			Data map[string]json.RawMessage `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), tc.name)
		require.Equal(t, 0, envelope.Code, tc.name)
		require.Len(t, envelope.Data, 1, "%s must only return reply", tc.name)
		var reply string
		require.NoError(t, json.Unmarshal(envelope.Data["reply"], &reply), tc.name)
		require.Equal(t, tc.want, reply, tc.name)
	}
}

func serviceBindGuideReplyForTest() string {
	return "该 QQ 尚未绑定账号。绑定步骤：1）打开 sub2api 网页并登录；2）进入「签到中心」→「QQ 群签到」；3）点击「生成绑定码」；4）在本群发送「绑定 你的6位绑定码」（例如：绑定 123456）。"
}

func TestQQBotAdminConfigMasksTokenAndKeepsExisting(t *testing.T) {
	h, settings := newQQBotHandlerFixture(t, nil)

	recorder := doQQBotRequest(h.GetAdminConfig, http.MethodGet, "/api/v1/admin/settings/check-in/qq-bot", "", nil)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.NotContains(t, recorder.Body.String(), testQQBotToken, "GET must not expose bot token")
	var got struct {
		Data struct {
			Enabled     bool `json:"enabled"`
			BotTokenSet bool `json:"bot_token_set"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
	require.True(t, got.Data.Enabled)
	require.True(t, got.Data.BotTokenSet)

	// token 留空表示保持原值，同时更新其它字段。
	updateBody := `{"enabled":true,"bot_token":"","group_whitelist":["GROUP_1"," GROUP_2 "],"cooldown_seconds":5,"max_requests_per_minute":30,"bind_code_ttl_minutes":15}`
	recorder = doQQBotRequest(h.UpdateAdminConfig, http.MethodPut, "/api/v1/admin/settings/check-in/qq-bot", updateBody, nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NotContains(t, recorder.Body.String(), testQQBotToken)
	var saved service.QQBotCheckInConfig
	require.NoError(t, json.Unmarshal([]byte(settings.values[service.SettingKeyQQBotCheckInConfig]), &saved))
	require.Equal(t, testQQBotToken, saved.BotToken, "empty token must keep existing token")
	require.Equal(t, 5, saved.CooldownSeconds)
	require.Equal(t, 30, saved.MaxRequestsPerMinute)
	require.Equal(t, 15, saved.BindCodeTTLMinutes)
	require.Equal(t, []string{"GROUP_1", "GROUP_2"}, saved.GroupWhitelist)

	// 非法参数 → 400。
	recorder = doQQBotRequest(h.UpdateAdminConfig, http.MethodPut, "/api/v1/admin/settings/check-in/qq-bot",
		`{"enabled":true,"bot_token":"","group_whitelist":[],"cooldown_seconds":3,"max_requests_per_minute":0,"bind_code_ttl_minutes":10}`, nil)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestQQBotAdminTriggerWordsAndBotCommands(t *testing.T) {
	h, settings := newQQBotHandlerFixture(t, nil)

	// 管理端保存自定义触发词。
	body := `{"enabled":true,"bot_token":"","group_whitelist":["GROUP_1"],"cooldown_seconds":0,"max_requests_per_minute":20,"bind_code_ttl_minutes":10,"triggers":{"checkin":["打卡","签到"],"status":["状态"],"balance":[],"unbind":["取消绑定"],"bind_prefix":"关联"}}`
	recorder := doQQBotRequest(h.UpdateAdminConfig, http.MethodPut, "/api/v1/admin/settings/check-in/qq-bot", body, nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Contains(t, recorder.Body.String(), `"bind_prefix":"关联"`)
	require.Contains(t, recorder.Body.String(), `"打卡"`)
	var saved service.QQBotCheckInConfig
	require.NoError(t, json.Unmarshal([]byte(settings.values[service.SettingKeyQQBotCheckInConfig]), &saved))
	require.Equal(t, "关联", saved.Triggers.BindPrefix)
	require.Equal(t, []string{"打卡", "签到"}, saved.Triggers.CheckIn)

	// 触发词跨动作重复 → 400。
	bad := `{"enabled":true,"bot_token":"","group_whitelist":["GROUP_1"],"cooldown_seconds":0,"max_requests_per_minute":20,"bind_code_ttl_minutes":10,"triggers":{"checkin":["签到"],"status":["签到"],"balance":[],"unbind":[],"bind_prefix":"绑定"}}`
	recorder = doQQBotRequest(h.UpdateAdminConfig, http.MethodPut, "/api/v1/admin/settings/check-in/qq-bot", bad, nil)
	require.Equal(t, http.StatusBadRequest, recorder.Code)

	// 网关拉取触发词：无令牌 401，有效令牌返回自定义触发词。
	recorder = doQQBotRequest(h.BotCommands, http.MethodGet, "/api/v1/bot/qq-checkin/commands", "", nil)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	recorder = doQQBotRequest(h.BotCommands, http.MethodGet, "/api/v1/bot/qq-checkin/commands", "", map[string]string{"X-Bot-Token": testQQBotToken})
	require.Equal(t, http.StatusOK, recorder.Code)
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Triggers service.QQBotTriggerWords `json:"triggers"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, "关联", envelope.Data.Triggers.BindPrefix)
	require.Equal(t, []string{"打卡", "签到"}, envelope.Data.Triggers.CheckIn)
	require.NotContains(t, recorder.Body.String(), testQQBotToken)
}

func TestQQBotAdminReplyTemplates(t *testing.T) {
	h, settings := newQQBotHandlerFixture(t, nil)

	body := `{"enabled":true,"bot_token":"","group_whitelist":["GROUP_1"],"cooldown_seconds":0,"max_requests_per_minute":20,"bind_code_ttl_minutes":10,"replies":{"balance":"余额[{balance}]","checkin_success":"签到 +{points}"}}`
	recorder := doQQBotRequest(h.UpdateAdminConfig, http.MethodPut, "/api/v1/admin/settings/check-in/qq-bot", body, nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var saved service.QQBotCheckInConfig
	require.NoError(t, json.Unmarshal([]byte(settings.values[service.SettingKeyQQBotCheckInConfig]), &saved))
	require.Equal(t, "余额[{balance}]", saved.Replies.Balance)
	require.Equal(t, "签到 +{points}", saved.Replies.CheckInSuccess)
	// 未提交的模板字段回落默认文案。
	require.Equal(t, service.DefaultQQBotReplyTemplates().BindGuide, saved.Replies.BindGuide)
	require.Contains(t, recorder.Body.String(), `"balance":"余额[{balance}]"`)

	recorder = doQQBotRequest(h.GetAdminConfig, http.MethodGet, "/api/v1/admin/settings/check-in/qq-bot", "", nil)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t, recorder.Body.String(), `"checkin_success":"签到 +{points}"`)

	// 过长模板 → 400。
	tooLong := `{"enabled":true,"bot_token":"","group_whitelist":["GROUP_1"],"cooldown_seconds":0,"max_requests_per_minute":20,"bind_code_ttl_minutes":10,"replies":{"balance":"` + strings.Repeat("长", 501) + `"}}`
	recorder = doQQBotRequest(h.UpdateAdminConfig, http.MethodPut, "/api/v1/admin/settings/check-in/qq-bot", tooLong, nil)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}
