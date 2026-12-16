package qqbotgateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const qqResponseBodyLimit = 64 * 1024

// QQClient 封装 QQ 官方机器人 OpenAPI（access_token、网关地址、群被动回复）。
type QQClient struct {
	cfg        Config
	httpClient *http.Client
	now        func() time.Time

	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
}

// NewQQClient 创建 QQ OpenAPI 客户端。
func NewQQClient(cfg Config) *QQClient {
	return &QQClient{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.HTTPTimeout},
		now:        time.Now,
	}
}

// AccessToken 返回缓存的 AppAccessToken，到期前 60 秒刷新。
func (c *QQClient) AccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.accessToken != "" && c.now().Before(c.expiresAt.Add(-60*time.Second)) {
		return c.accessToken, nil
	}

	body, err := json.Marshal(map[string]string{
		"appId":        c.cfg.AppID,
		"clientSecret": c.cfg.AppSecret,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.QQTokenURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 QQ access_token 失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, qqResponseBodyLimit))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("QQ access_token HTTP %d", resp.StatusCode)
	}
	var payload struct {
		AccessToken string          `json:"access_token"`
		ExpiresIn   json.RawMessage `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析 QQ access_token 响应失败: %w", err)
	}
	if strings.TrimSpace(payload.AccessToken) == "" {
		return "", errors.New("QQ access_token 响应缺少 access_token")
	}
	expiresIn := parseExpiresIn(payload.ExpiresIn)
	c.accessToken = payload.AccessToken
	c.expiresAt = c.now().Add(time.Duration(expiresIn) * time.Second)
	return c.accessToken, nil
}

func parseExpiresIn(raw json.RawMessage) int {
	if len(raw) > 0 {
		var n int
		if err := json.Unmarshal(raw, &n); err == nil && n > 0 {
			return n
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if v, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && v > 0 {
				return v
			}
		}
	}
	return 7200
}

// GatewayURL 获取 WebSocket 网关地址。
func (c *QQClient) GatewayURL(ctx context.Context) (string, error) {
	token, err := c.AccessToken(ctx)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.QQAPIBase+"/gateway", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "QQBot "+token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取 QQ 网关地址失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, qqResponseBodyLimit))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("获取 QQ 网关地址 HTTP %d", resp.StatusCode)
	}
	var payload struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析 QQ 网关地址失败: %w", err)
	}
	if strings.TrimSpace(payload.URL) == "" {
		return "", errors.New("QQ 网关地址为空")
	}
	return payload.URL, nil
}

// ReplyGroupMessage 通过 msg_id 被动回复群消息（每条用户消息仅回复一条）。
func (c *QQClient) ReplyGroupMessage(ctx context.Context, groupOpenID, msgID, content string) error {
	token, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{
		"msg_id":   msgID,
		"msg_seq":  1,
		"msg_type": 0,
		"content":  content,
	})
	if err != nil {
		return err
	}
	endpoint := c.cfg.QQAPIBase + "/v2/groups/" + url.PathEscape(groupOpenID) + "/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "QQBot "+token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送 QQ 群回复失败: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, qqResponseBodyLimit))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("发送 QQ 群回复 HTTP %d", resp.StatusCode)
	}
	return nil
}
