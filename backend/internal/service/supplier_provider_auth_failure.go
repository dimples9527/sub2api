package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// SupplierProviderReauthRequiredError 表示本地登录会话不可用（会话缺失、刷新凭据失效或数据接口认证失败），
// 需要用户手动刷新 Token 或重新登录。同步链路不允许再自动用密码登录，避免消耗上游登录会话签发额度。
type SupplierProviderReauthRequiredError struct {
	Err error
}

func (e *SupplierProviderReauthRequiredError) Error() string {
	if e == nil || e.Err == nil {
		return "本地登录会话不可用"
	}
	return e.Err.Error()
}

func (e *SupplierProviderReauthRequiredError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func wrapSupplierProviderReauthRequired(err error) error {
	if err == nil {
		return nil
	}
	if IsSupplierProviderReauthRequired(err) {
		return err
	}
	return &SupplierProviderReauthRequiredError{Err: err}
}

func IsSupplierProviderReauthRequired(err error) bool {
	var target *SupplierProviderReauthRequiredError
	return errors.As(err, &target)
}

// SupplierProviderAuthFailureError 表示供应商账号认证失败，而不是普通网络或基础设施错误。
type SupplierProviderAuthFailureError struct {
	Err error
}

func (e *SupplierProviderAuthFailureError) Error() string {
	if e == nil || e.Err == nil {
		return "supplier provider authentication failed"
	}
	return e.Err.Error()
}

func (e *SupplierProviderAuthFailureError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func wrapSupplierProviderAuthFailure(err error) error {
	if err == nil {
		return nil
	}
	if IsSupplierProviderAuthFailure(err) {
		return err
	}
	return &SupplierProviderAuthFailureError{Err: err}
}

func IsSupplierProviderAuthFailure(err error) bool {
	var target *SupplierProviderAuthFailureError
	return errors.As(err, &target)
}

// SupplierProviderSessionFailureError 表示无法获取或准备供应商登录会话。
// 它不等同于账号认证失败，例如缓存、登录锁或网络基础设施异常不应自动停用供应商。
type SupplierProviderSessionFailureError struct {
	Err error
}

func (e *SupplierProviderSessionFailureError) Error() string {
	if e == nil || e.Err == nil {
		return "supplier provider session preparation failed"
	}
	return e.Err.Error()
}

func (e *SupplierProviderSessionFailureError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func wrapSupplierProviderSessionFailure(err error) error {
	if err == nil || IsSupplierProviderSessionFailure(err) {
		return err
	}
	return &SupplierProviderSessionFailureError{Err: err}
}

func IsSupplierProviderSessionFailure(err error) bool {
	var target *SupplierProviderSessionFailureError
	return errors.As(err, &target)
}

func supplierProviderSessionFailureWithFinishError(sessionErr, finishErr error) error {
	if sessionErr == nil {
		return finishErr
	}
	if finishErr == nil {
		return sessionErr
	}
	return fmt.Errorf("%w；完成供应商成本回补运行记录失败: %v", sessionErr, finishErr)
}

const supplierProviderAuthFailureDisableMessage = "供应商登录失败，已自动停用。请检查账号、密码和打码配置，处理完成后手动重新启用。"

const supplierProviderAuthSessionIssuanceLimitCode = "AUTH_SESSION_ISSUANCE_LIMIT"

var (
	supplierProviderAuthRetryPrefixPattern = regexp.MustCompile(`(?i)^supplier\s+(?:newapi|sub2api)\s+[a-z_ ]+?\s+failed after auth retry:\s*`)
	// 兼容 "supplier sub2api newapi login failed with HTTP 429" 这类带多段标签的错误包装。
	supplierProviderAuthUpstreamHTTPPattern = regexp.MustCompile(`(?i)^(?:supplier\s+(?:newapi|sub2api)\s+[a-z_ ]+?\s+failed with\s+)?HTTP\s+(\d{3}):\s*`)
	// 匹配本系统在错误前拼接的英文包装（如 "failed with HTTP 429: "、"failed after auth retry: "），
	// 用于在短语判定前剥离，避免包装里的固定词（如 "login failed"）被误判为上游认证失败。
	supplierProviderErrorPrefixPattern = regexp.MustCompile(`(?i)supplier\s+(?:newapi|sub2api)\s+[a-z_ ]+?\s+failed\s+(?:with\s+HTTP\s+\d{3}|after\s+auth\s+retry):\s*`)
)

// stripSupplierProviderErrorPrefixes 去掉本系统拼接的错误包装前缀，只保留上游原始错误内容。
func stripSupplierProviderErrorPrefixes(message string) string {
	return strings.TrimSpace(supplierProviderErrorPrefixPattern.ReplaceAllString(message, ""))
}

// supplierProviderAuthRateLimited 判断上游响应是否属于限流类错误。
// 其中 New API 的 AUTH_SESSION_ISSUANCE_LIMIT 表示统计窗口内该账号的登录会话签发次数达到上限，
// 属于登录频率限制而非账号密码错误，不应作为认证失败自动停用供应商。
func supplierProviderAuthRateLimited(status int, raw []byte) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	if len(raw) == 0 {
		return false
	}
	var resp struct {
		Code any `json:"code"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Code == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(fmt.Sprint(resp.Code)), supplierProviderAuthSessionIssuanceLimitCode)
}

func supplierProviderAuthRateLimitMessage() string {
	return "上游登录受限：该账号在时间窗口内的登录会话签发次数已达上限（HTTP 429 / " +
		supplierProviderAuthSessionIssuanceLimitCode + "，非接口调用额度限制），请稍后重试"
}

// supplierProviderRefreshFailureNeedsReauth 区分刷新 Token 失败的原因：
// 仅当上游明确拒绝刷新凭据（401/403、业务认证短语、Refresh Token 失效提示）时才需要人工重新登录；
// 网络错误、5xx 与 429 属于瞬时故障，应保留缓存凭据等待下次再试。
func supplierProviderRefreshFailureNeedsReauth(err error) bool {
	if err == nil {
		return false
	}
	var statusErr supplierSub2APIHTTPStatusError
	if errors.As(err, &statusErr) {
		switch {
		case statusErr.status == http.StatusUnauthorized || statusErr.status == http.StatusForbidden:
			return true
		case statusErr.status == http.StatusTooManyRequests || statusErr.status >= http.StatusInternalServerError:
			return false
		}
		text := strings.ToLower(statusErr.code + " " + statusErr.message)
		return supplierRefreshTokenInvalidText(text) || supplierNewAPIAuthPhrase(text) || supplierSub2APIAuthPhrase(text)
	}
	text := strings.ToLower(stripSupplierProviderErrorPrefixes(err.Error()))
	return supplierRefreshTokenInvalidText(text) || supplierNewAPIAuthPhrase(text) || supplierSub2APIAuthPhrase(text)
}

func supplierRefreshTokenInvalidText(text string) bool {
	if !strings.Contains(text, "refresh") {
		return false
	}
	for _, marker := range []string{
		"invalid", "expired", "revoked", "mismatch", "missing", "not found",
		"invalid_grant", "无效", "过期", "失效", "不存在",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

// supplierProviderRefreshFailure 把刷新 Token 失败转换为同步链路可识别的错误：
// 凭据失效需要人工重新登录，其余错误原样返回以保留缓存并等待重试。
func supplierProviderRefreshFailure(err error) error {
	if err == nil {
		return nil
	}
	if supplierProviderRefreshFailureNeedsReauth(err) {
		return wrapSupplierProviderReauthRequired(err)
	}
	return err
}

// supplierProviderReauthRequiredReason 生成“需重新登录”状态与同步失败提示中展示的原因。
func supplierProviderReauthRequiredReason(err error) string {
	detail := simplifySupplierProviderAuthDetail(sanitizeSupplierProviderAuthError(err))
	if detail == "" {
		detail = "上游登录会话已失效"
	}
	// 底层错误已经带明确操作指引时不再追加，避免出现“请重新登录；请手动刷新 Token 或重新登录”这类重复提示。
	if strings.Contains(detail, "重新登录") || strings.Contains(detail, "刷新 Token") {
		return detail
	}
	return detail + "；请手动刷新 Token 或重新登录"
}

// simplifySupplierProviderAuthDetail 去掉本系统重复包装的英文前缀，
// 保留 HTTP 状态码和上游返回的原始错误内容，让失败原因一眼可读。
func simplifySupplierProviderAuthDetail(detail string) string {
	simplified := supplierProviderAuthRetryPrefixPattern.ReplaceAllString(detail, "")
	simplified = supplierProviderAuthUpstreamHTTPPattern.ReplaceAllString(simplified, "上游返回 HTTP $1：")
	return strings.TrimSpace(simplified)
}

// supplierProviderAuthFailureReason 把脱敏后的底层认证错误放在最前面，
// 再附自动停用引导文案，便于在列表的同步原因与供应商停用原因中直接看到具体失败点。
func supplierProviderAuthFailureReason(err error) string {
	detail := simplifySupplierProviderAuthDetail(sanitizeSupplierProviderAuthError(err))
	if detail == "" {
		return supplierProviderAuthFailureDisableMessage
	}
	return detail + "；" + supplierProviderAuthFailureDisableMessage
}
