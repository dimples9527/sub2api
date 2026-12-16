package qqbotgateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const backendResponseBodyLimit = 64 * 1024

// BackendClient 调用 sub2api 的 QQ 机器人单一动作接口。
type BackendClient struct {
	baseURL    string
	botToken   string
	httpClient *http.Client
}

// NewBackendClient 创建 sub2api 回调客户端。
func NewBackendClient(cfg Config) *BackendClient {
	return &BackendClient{
		baseURL:    strings.TrimRight(cfg.APIBaseURL, "/"),
		botToken:   cfg.BotToken,
		httpClient: &http.Client{Timeout: cfg.HTTPTimeout},
	}
}

type botEventPayload struct {
	EventID     string `json:"event_id"`
	OpenID      string `json:"openid"`
	GroupOpenID string `json:"group_openid"`
	Code        string `json:"code,omitempty"`
}

// FetchTriggers 拉取后台配置的群内触发词（仅需 X-Bot-Token，只返回触发词配置）。
func (c *BackendClient) FetchTriggers(ctx context.Context) (TriggerWords, error) {
	endpoint := c.baseURL + "/api/v1/bot/qq-checkin/commands"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return TriggerWords{}, err
	}
	req.Header.Set("X-Bot-Token", c.botToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return TriggerWords{}, fmt.Errorf("拉取触发词配置失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, backendResponseBodyLimit))
	if err != nil {
		return TriggerWords{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return TriggerWords{}, fmt.Errorf("拉取触发词配置 HTTP %d", resp.StatusCode)
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Triggers TriggerWords `json:"triggers"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return TriggerWords{}, fmt.Errorf("解析触发词配置响应失败: %w", err)
	}
	if envelope.Code != 0 {
		return TriggerWords{}, fmt.Errorf("拉取触发词配置业务错误码 %d", envelope.Code)
	}
	triggers := envelope.Data.Triggers
	if triggers.isEmpty() {
		return DefaultTriggerWords(), nil
	}
	// 后台校验已保证前缀非空；这里对旧/异常响应兜底，避免绑定指令失效。
	if strings.TrimSpace(triggers.BindPrefix) == "" {
		triggers.BindPrefix = "绑定"
	}
	return triggers, nil
}

// Send 调用 /api/v1/bot/qq-checkin/{action}，返回服务端拼装的回复文案。
func (c *BackendClient) Send(ctx context.Context, cmd Command, msgID, openID, groupOpenID string) (string, error) {
	payload := botEventPayload{
		EventID:     msgID,
		OpenID:      openID,
		GroupOpenID: groupOpenID,
	}
	if cmd.Action == ActionBind {
		payload.Code = cmd.Code
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	endpoint := c.baseURL + "/api/v1/bot/qq-checkin/" + cmd.Action
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Bot-Token", c.botToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用 sub2api 失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, backendResponseBodyLimit))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("sub2api HTTP %d", resp.StatusCode)
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Reply string `json:"reply"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", fmt.Errorf("解析 sub2api 响应失败: %w", err)
	}
	if envelope.Code != 0 {
		return "", fmt.Errorf("sub2api 业务错误码 %d", envelope.Code)
	}
	return envelope.Data.Reply, nil
}
