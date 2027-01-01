package service

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSupplierProviderAuthTokenPublicSnapshotMasksSecret(t *testing.T) {
	token := SupplierProviderAuthToken{
		AccessToken:  "0123456789abcdef0123456789abcdef",
		TokenType:    "Bearer",
		ExpiresAt:    time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC),
		UserID:       42,
		CookieHeader: "session=full-cookie-value",
	}

	snapshot := publicSupplierProviderAuthTokenSnapshot(token, time.Minute, time.Date(2026, 8, 5, 11, 59, 30, 0, time.UTC))

	require.Equal(t, 32, snapshot.TokenLength)
	require.Equal(t, "0123…cdef", snapshot.TokenSummary)
	require.NotContains(t, snapshot.TokenSummary, token.AccessToken)
	require.NotContains(t, snapshot.TokenSummary, token.CookieHeader)
	require.True(t, snapshot.CookiePresent)
	require.Equal(t, "Bearer", snapshot.TokenType)
	require.Equal(t, int64(30), snapshot.RemainingSeconds)
	require.NotEmpty(t, snapshot.TokenFingerprint)
}

func TestSupplierProviderAuthTokenPublicSnapshotReportsCachedCookieSession(t *testing.T) {
	now := time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)
	token := SupplierProviderAuthToken{
		CookieHeader: "session=cached-cookie",
		ExpiresAt:    now.Add(time.Minute),
	}

	snapshot := publicSupplierProviderAuthTokenSnapshot(token, time.Minute, now)

	require.Equal(t, SupplierProviderAuthCacheCached, snapshot.Status)
	require.True(t, snapshot.Cached)
	require.True(t, snapshot.CookiePresent)
	require.Empty(t, snapshot.TokenSummary)
	require.Empty(t, snapshot.TokenFingerprint)
	require.Zero(t, snapshot.TokenLength)
}

func TestSupplierProviderAuthTokenPublicSnapshotKeepsTimeExpiredTokenUsable(t *testing.T) {
	now := time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)
	token := SupplierProviderAuthToken{
		AccessToken: "expired-token",
		ExpiresAt:   now.Add(-time.Second),
	}

	snapshot := publicSupplierProviderAuthTokenSnapshot(token, 0, now)

	// 新策略：时间过期不主动判失效，等待接口鉴权失败后再清理。
	require.Equal(t, SupplierProviderAuthCacheCached, snapshot.Status)
	require.Equal(t, int64(0), snapshot.RemainingSeconds)
}

func TestSanitizeSupplierProviderAuthErrorRemovesSecrets(t *testing.T) {
	err := errors.New("login failed token=full-access-token cookie=session=secret password=plain-password redis://user:pass@example.internal:6379")

	message := sanitizeSupplierProviderAuthError(err)

	require.NotContains(t, message, "full-access-token")
	require.NotContains(t, message, "session=secret")
	require.NotContains(t, message, "plain-password")
	require.NotContains(t, message, "redis://")
	require.Contains(t, strings.ToLower(message), "redacted")
	require.LessOrEqual(t, len(message), supplierProviderAuthErrorLimit)
}

func TestSanitizeSupplierProviderAuthErrorRemovesHeadersAndJSONSecrets(t *testing.T) {
	err := errors.New(`request failed Authorization: Bearer auth-secret "access_token":"json-secret" Cookie: sid=cookie-secret; refresh=refresh-secret`)

	message := sanitizeSupplierProviderAuthError(err)

	require.NotContains(t, message, "auth-secret")
	require.NotContains(t, message, "json-secret")
	require.NotContains(t, message, "cookie-secret")
	require.NotContains(t, message, "refresh-secret")
	require.Contains(t, message, "[REDACTED]")
}

func TestSupplierProviderAuthFailureReasonPutsConcreteErrorFirst(t *testing.T) {
	err := wrapSupplierProviderAuthFailure(errors.New(
		"supplier sub2api accounts failed after auth retry: supplier sub2api accounts failed with HTTP 401: 未登录或会话已过期",
	))

	message := supplierProviderAuthFailureReason(err)

	require.True(t, strings.HasPrefix(message, "上游返回 HTTP 401：未登录或会话已过期；"), message)
	require.Contains(t, message, supplierProviderAuthFailureDisableMessage)
	require.NotContains(t, message, "failed after auth retry")
}

func TestSupplierProviderAuthFailureReasonSimplifiesMultiWordLabel(t *testing.T) {
	err := wrapSupplierProviderAuthFailure(errors.New(
		`supplier sub2api newapi login failed with HTTP 401: {"code":"AUTH_INVALID_TOKEN","message":"unauthorized"}`,
	))

	message := supplierProviderAuthFailureReason(err)

	require.True(t, strings.HasPrefix(message, `上游返回 HTTP 401：{"code":"AUTH_INVALID_TOKEN"`), message)
	require.NotContains(t, message, "supplier sub2api")
}

func TestSupplierProviderAuthPhraseIgnoresWrapperPrefix(t *testing.T) {
	raw := []byte(`{"code":"AUTH_SESSION_ISSUANCE_LIMIT","message":"Too Many Requests","success":false}`)
	err := errors.New("supplier sub2api newapi login failed with HTTP 429: " + string(raw))

	require.Equal(t, string(raw), stripSupplierProviderErrorPrefixes(err.Error()))
	require.False(t, supplierNewAPILoginAuthFailure(http.StatusTooManyRequests, raw, err))
	require.False(t, supplierSub2APILoginAuthFailure(http.StatusTooManyRequests, raw, err))
	require.True(t, supplierProviderAuthRateLimited(http.StatusTooManyRequests, raw))
}

func TestSupplierProviderAuthFailureReasonFallsBackToDisableMessage(t *testing.T) {
	require.Equal(t, supplierProviderAuthFailureDisableMessage, supplierProviderAuthFailureReason(nil))
}

func TestSupplierProviderAuthEventInputNormalizesDefaults(t *testing.T) {
	now := time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)
	event := SupplierProviderAuthEventInput{
		ProviderID: 42,
		EventType:  SupplierProviderAuthEventLoginSuccess,
		StartedAt:  now,
		FinishedAt: now.Add(250 * time.Millisecond),
	}

	record := normalizeSupplierProviderAuthEvent(event)

	require.Equal(t, int64(42), record.ProviderID)
	require.Equal(t, SupplierProviderAuthSourceUnknown, record.Source)
	require.Equal(t, SupplierProviderAuthStatusSuccess, record.Status)
	require.Equal(t, int64(250), record.DurationMS)
	require.Equal(t, now, record.StartedAt)
	require.Equal(t, now.Add(250*time.Millisecond), record.FinishedAt)
}

func TestSupplierProviderAuthEventInputNormalizesRefreshEvents(t *testing.T) {
	now := time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)
	token := SupplierProviderAuthToken{
		AccessToken:  "new-access-token",
		RefreshToken: "sensitive-refresh-token",
		ExpiresAt:    now.Add(time.Hour),
	}

	for _, tt := range []struct {
		name      string
		eventType SupplierProviderAuthEventType
		want      SupplierProviderAuthStatus
	}{
		{name: "success", eventType: SupplierProviderAuthEventRefreshSuccess, want: SupplierProviderAuthStatusSuccess},
		{name: "failed", eventType: SupplierProviderAuthEventRefreshFailed, want: SupplierProviderAuthStatusFailed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			record := normalizeSupplierProviderAuthEvent(SupplierProviderAuthEventInput{
				ProviderID: 42,
				EventType:  tt.eventType,
				StartedAt:  now,
				FinishedAt: now.Add(time.Second),
				Token:      &token,
			})

			require.Equal(t, tt.want, record.Status)
			require.Equal(t, supplierProviderAuthTokenFingerprint("new-access-token"), record.TokenFingerprint)
			require.NotEqual(t, "sensitive-refresh-token", record.TokenFingerprint)
			require.Equal(t, len("new-access-token"), record.TokenLength)
		})
	}
}

func TestSupplierProviderReauthRequiredReasonDoesNotDuplicateGuidance(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "local missing session keeps explicit action",
			err:  wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请点击「重新登录」")),
			want: "本地没有可用的登录会话，请点击「重新登录」",
		},
		{
			name: "generic failure appends guidance once",
			err:  wrapSupplierProviderReauthRequired(errors.New("refresh token expired")),
			want: "refresh token expired；请手动刷新 Token 或重新登录",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, supplierProviderReauthRequiredReason(tt.err))
		})
	}
}
