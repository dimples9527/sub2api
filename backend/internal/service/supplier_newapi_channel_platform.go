package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// New API 管理员渠道列表（/api/channel/）的分页上限，避免异常 total 导致无限请求。
const supplierNewAPIChannelMaxPages = 50

// FetchChannelGroupPlatforms 从 New API 管理员渠道列表反推「分组名 → 本项目业务平台」。
// New API 的用户分组接口不返回 platform，但管理员渠道的 type 代表上游协议，group
// 是该渠道服务的分组列表（逗号分隔）。仅当某个分组下所有启用渠道都指向同一平台时才采信，
// 出现多平台混杂时放弃推导，避免一键创建建出错误平台的账号。
//
// 渠道接口失败（普通用户账号无管理员权限、老版本无此接口等）由调用方降级处理，
// 不影响分组同步本身。
func (c *SupplierNewAPIClient) FetchChannelGroupPlatforms(ctx context.Context, provider *SupplierProvider, password string) (map[string]string, error) {
	if c == nil || provider == nil {
		return nil, fmt.Errorf("supplier newapi client is unavailable")
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.ensureSession(ctx, provider, password)
		if err != nil {
			return nil, err
		}
		platforms, err := c.fetchChannelGroupPlatformsWithSession(ctx, provider, session)
		if err == nil {
			return platforms, nil
		}
		if attempt == 0 && supplierNewAPIAuthFailure(0, nil, err) {
			if retryErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); retryErr != nil {
				return nil, retryErr
			}
			lastErr = err
			continue
		}
		if supplierNewAPIAuthFailure(0, nil, err) {
			return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi channels failed after auth retry: %w", err))
		}
		return nil, err
	}
	return nil, lastErr
}

func (c *SupplierNewAPIClient) fetchChannelGroupPlatformsWithSession(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) (map[string]string, error) {
	counts := make(map[string]map[string]int)
	for page := 1; page <= supplierNewAPIChannelMaxPages; page++ {
		path := fmt.Sprintf("/api/channel/?p=%d&page_size=100", page)
		raw, _, err := c.authenticatedGet(ctx, provider, session, path, "channels")
		if err != nil {
			return nil, err
		}
		items, total, err := parseSupplierNewAPIChannelPlatforms(raw)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if item.Platform == "" {
				continue
			}
			for _, groupName := range item.Groups {
				if counts[groupName] == nil {
					counts[groupName] = make(map[string]int)
				}
				counts[groupName][item.Platform]++
			}
		}
		if len(items) == 0 || page*100 >= total {
			break
		}
	}
	platforms := make(map[string]string, len(counts))
	for groupName, byPlatform := range counts {
		// 只有一个平台时才有明确结论；多平台混杂时保留为空，走人工选择兜底。
		if len(byPlatform) == 1 {
			for platform := range byPlatform {
				platforms[groupName] = platform
			}
		}
	}
	return platforms, nil
}

type supplierNewAPIChannelPlatformItem struct {
	Groups   []string
	Platform string
}

func parseSupplierNewAPIChannelPlatforms(payload []byte) ([]supplierNewAPIChannelPlatformItem, int, error) {
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Items []struct {
				Type   any    `json:"type"`
				Group  string `json:"group"`
				Status any    `json:"status"`
			} `json:"items"`
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &resp); err != nil {
		return nil, 0, fmt.Errorf("decode supplier newapi channels response: %w", err)
	}
	if !resp.Success {
		return nil, 0, fmt.Errorf("supplier newapi channels failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	items := make([]supplierNewAPIChannelPlatformItem, 0, len(resp.Data.Items))
	for _, rawItem := range resp.Data.Items {
		if !supplierNewAPIChannelEnabled(rawItem.Status) {
			continue
		}
		platform := supplierNewAPIChannelTypeToPlatform(rawItem.Type)
		if platform == "" {
			continue
		}
		groups := make([]string, 0, 2)
		for _, name := range strings.Split(rawItem.Group, ",") {
			if trimmed := strings.TrimSpace(name); trimmed != "" {
				groups = append(groups, trimmed)
			}
		}
		if len(groups) == 0 {
			continue
		}
		items = append(items, supplierNewAPIChannelPlatformItem{Groups: groups, Platform: platform})
	}
	return items, resp.Data.Total, nil
}

// supplierNewAPIChannelEnabled 仅采纳启用渠道；New API 中 status=1 代表启用。
func supplierNewAPIChannelEnabled(raw any) bool {
	switch v := raw.(type) {
	case nil:
		return true
	case bool:
		return v
	case float64:
		return v == 1
	case json.Number:
		n, err := v.Int64()
		return err == nil && n == 1
	case int:
		return v == 1
	case int64:
		return v == 1
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "" || s == "1" || s == "enabled" || s == "active" || s == "true"
	default:
		return true
	}
}

// supplierNewAPIChannelTypeToPlatform 把 New API 渠道类型映射到本项目的具体平台标识。
// 数字枚举来自 New API constant/channel.go；字符串形式兼容返回渠道类型名的版本。
// 只映射有明确一一对应关系的渠道，中转/聚合/未知类型返回空字符串，不猜测。
func supplierNewAPIChannelTypeToPlatform(raw any) string {
	switch v := raw.(type) {
	case float64:
		return supplierNewAPIChannelTypeCodeToPlatform(int(v))
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return ""
		}
		return supplierNewAPIChannelTypeCodeToPlatform(int(n))
	case int:
		return supplierNewAPIChannelTypeCodeToPlatform(v)
	case int64:
		return supplierNewAPIChannelTypeCodeToPlatform(int(v))
	case string:
		return supplierNewAPIChannelTypeNameToPlatform(v)
	default:
		return ""
	}
}

func supplierNewAPIChannelTypeCodeToPlatform(code int) string {
	switch code {
	case 1, 57: // OpenAI, ChatGPT Subscription (Codex)
		return PlatformOpenAI
	case 14: // Anthropic
		return PlatformAnthropic
	case 16, 26: // Zhipu, ZhipuV4
		return PlatformZhipu
	case 24: // Gemini
		return PlatformGemini
	case 25: // Moonshot
		return PlatformKimi
	case 35: // MiniMax
		return PlatformMiniMax
	case 43: // DeepSeek
		return PlatformDeepseek
	case 48: // xAI
		return PlatformGrok
	case 64: // OpenCode
		return PlatformOpenCodeGo
	default:
		return ""
	}
}

func supplierNewAPIChannelTypeNameToPlatform(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "openai", "codex", "chatgpt subscription (codex)":
		return PlatformOpenAI
	case "anthropic", "claude":
		return PlatformAnthropic
	case "zhipu", "zhipuv4", "glm":
		return PlatformZhipu
	case "gemini":
		return PlatformGemini
	case "moonshot", "kimi":
		return PlatformKimi
	case "minimax":
		return PlatformMiniMax
	case "deepseek":
		return PlatformDeepseek
	case "xai", "grok":
		return PlatformGrok
	case "opencode", "opencode_go":
		return PlatformOpenCodeGo
	default:
		if code, err := strconv.Atoi(strings.TrimSpace(name)); err == nil {
			return supplierNewAPIChannelTypeCodeToPlatform(code)
		}
		return ""
	}
}

// FetchNewAPIGroupDescriptions 读取 New API 用户分组接口的 desc，用作备注同步来源。
// 接口按供应商配置的 GroupsURL 调用（/api/user/self/groups 或兼容的 /api/group/）。
func (c *SupplierNewAPIClient) FetchNewAPIGroupDescriptions(ctx context.Context, provider *SupplierProvider, password string) (map[string]string, error) {
	if c == nil || provider == nil {
		return nil, fmt.Errorf("supplier newapi client is unavailable")
	}
	// New API 的分组描述走用户分组接口，避免误用 sub2api 风格的 AvailableGroupsURL。
	groupsPath := firstSupplierSub2APIString(provider.GroupsURL, defaultSupplierNewAPISelfGroupsPath)
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.ensureSession(ctx, provider, password)
		if err != nil {
			return nil, err
		}
		raw, status, err := c.authenticatedGet(ctx, provider, session, groupsPath, "groups_desc")
		if err == nil {
			groups, _, parseErr := supplierNewAPIGroupIndexes(raw)
			if parseErr != nil {
				return nil, parseErr
			}
			descriptions := make(map[string]string, len(groups))
			for _, group := range groups {
				if group.Description != "" {
					descriptions[group.Name] = group.Description
				}
			}
			return descriptions, nil
		}
		if attempt == 0 && supplierNewAPIAuthFailure(status, raw, err) {
			if retryErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); retryErr != nil {
				return nil, retryErr
			}
			lastErr = err
			continue
		}
		if supplierNewAPIAuthFailure(status, raw, err) {
			return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi groups_desc failed after auth retry: %w", err))
		}
		return nil, err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("supplier newapi group descriptions failed after auth retry")
	}
	logger.LegacyPrintf("supplier_newapi_client", "group descriptions fetch failed provider_id=%d reason=%s", provider.ID, supplierSub2APIErrorText(lastErr))
	return nil, lastErr
}
