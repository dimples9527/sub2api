package service

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSupplierNewAPIClientStopsWhenRedisIsUnavailable(t *testing.T) {
	tests := []struct {
		name                 string
		preloadRefreshToken  bool
		configure            func(*supplierSub2APIFakeTokenCache)
		expectedRefreshCalls int32
	}{
		{
			name: "get failure",
			configure: func(cache *supplierSub2APIFakeTokenCache) {
				cache.getErr = errors.New("redis get unavailable")
			},
		},
		{
			name:                "lock failure",
			preloadRefreshToken: true,
			configure: func(cache *supplierSub2APIFakeTokenCache) {
				cache.lockErr = errors.New("redis lock unavailable")
			},
		},
		{
			name:                "set failure",
			preloadRefreshToken: true,
			configure: func(cache *supplierSub2APIFakeTokenCache) {
				cache.setErr = errors.New("redis set unavailable")
			},
			expectedRefreshCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := newSupplierSub2APIFakeTokenCache()
			if tt.preloadRefreshToken {
				cache.preload(42, SupplierProviderAuthToken{
					AccessToken:  "old-access-token",
					RefreshToken: "old-refresh-token",
					TokenType:    "Bearer",
					ExpiresAt:    time.Now().Add(time.Minute),
					UserID:       42,
				})
			}
			tt.configure(cache)
			var loginCalls, refreshCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/user/login":
					loginCalls.Add(1)
					_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"newapi-token","access_expires_at":4102444800,"user":{"id":42}}}`))
				case "/api/user/auth/refresh":
					refreshCalls.Add(1)
					_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"newapi-token","access_expires_at":4102444800,"user":{"id":42}}}`))
				default:
					_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
				}
			}))
			defer server.Close()

			client := NewSupplierNewAPIClient(server.Client(), cache, nil)
			_, err := client.FetchBalance(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret")
			require.Error(t, err)
			require.False(t, IsSupplierProviderAuthFailure(err))
			require.True(t, IsSupplierProviderSessionFailure(err))
			require.Equal(t, tt.expectedRefreshCalls, refreshCalls.Load())
			require.Zero(t, loginCalls.Load())
		})
	}
}

func TestSupplierNewAPIClientRecordsCacheMissAndLoginSuccess(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	auditor := &supplierProviderAuthAuditorSpy{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"audited-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	client.SetAuthAuditor(auditor)
	_, err := client.FetchBalance(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret")
	require.Error(t, err)
	require.True(t, IsSupplierProviderReauthRequired(err))
	require.Contains(t, auditor.eventTypes(), SupplierProviderAuthEventCacheMiss)
	require.NotContains(t, auditor.eventTypes(), SupplierProviderAuthEventLoginSuccess)

	_, err = client.Reauthenticate(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret")
	require.NoError(t, err)
	require.Contains(t, auditor.eventTypes(), SupplierProviderAuthEventLoginSuccess)
}

type supplierTurnstileSolverStub struct {
	token string
}

func (s supplierTurnstileSolverStub) PrepareToken(context.Context, *SupplierProvider, string, func(context.Context) (string, error)) (string, error) {
	return s.token, nil
}

func supplierNewAPICacheTestProvider(baseURL string) *SupplierProvider {
	return &SupplierProvider{
		ID:           42,
		Code:         "supplier-newapi-cache",
		ProviderType: SupplierProviderTypeNewAPI,
		BaseURL:      baseURL,
		LoginURL:     "/api/user/login",
		BalanceURL:   "/api/user/self",
		Username:     "root",
	}
}

func TestSupplierNewAPIClientRecordsRefreshAuditWithoutRefreshToken(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "old-access-token",
		RefreshToken: "old-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Minute),
		UserID:       42,
	})
	auditor := &supplierProviderAuthAuditorSpy{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			require.Equal(t, "new_api_refresh=old-refresh-token", r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"fresh-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/login":
			t.Fatalf("unexpected login after successful refresh")
		case "/api/user/self":
			require.Equal(t, "Bearer fresh-access-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	client.SetAuthAuditor(auditor)
	_, err := client.FetchBalance(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret")

	require.NoError(t, err)
	auditor.mu.Lock()
	events := append([]SupplierProviderAuthEventInput(nil), auditor.events...)
	auditor.mu.Unlock()
	var refreshEvent *SupplierProviderAuthEventInput
	for i := range events {
		if events[i].EventType == SupplierProviderAuthEventRefreshSuccess {
			refreshEvent = &events[i]
			break
		}
	}
	require.NotNil(t, refreshEvent)
	require.NotNil(t, refreshEvent.Token)
	require.Equal(t, "fresh-access-token", refreshEvent.Token.AccessToken)
	require.Empty(t, refreshEvent.Token.RefreshToken)
}

func TestSupplierNewAPIClientFetchRechargeAmountParsesRechargeLogs(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "recharge-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(30 * time.Minute),
		UserID:      42,
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/log/self":
			require.Equal(t, "1", r.URL.Query().Get("p"))
			require.Equal(t, "100", r.URL.Query().Get("page_size"))
			require.Equal(t, "1", r.URL.Query().Get("type"))
			loc := time.FixedZone("Asia/Shanghai", 8*60*60)
			start := time.Date(2026, 8, 18, 0, 0, 0, 0, loc)
			require.Equal(t, strconv.FormatInt(start.Unix(), 10), r.URL.Query().Get("start_timestamp"))
			require.Equal(t, strconv.FormatInt(start.AddDate(0, 0, 1).Add(-time.Second).Unix(), 10), r.URL.Query().Get("end_timestamp"))
			_, _ = w.Write([]byte(`{
				"success":true,
				"message":"",
				"data":{"page":1,"page_size":100,"total":3,"items":[
					{"id":1,"created_at":1787056759,"type":1,"content":"充值金额: ¥50.000000 额度"},
					{"id":2,"created_at":1787023290,"type":1,"content":"充值金额: ¥50.000000 额度"},
					{"id":3,"created_at":1787000000,"type":1,"content":"其他系统日志"}
				]}}
			`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	amount, err := client.FetchRechargeAmount(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret", time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	require.Equal(t, 100.0, amount)
}

func TestSupplierNewAPIClientFetchRechargeAmountLoadsAllPages(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "recharge-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(30 * time.Minute),
		UserID:      42,
	})
	requestedPages := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/log/self":
			page := r.URL.Query().Get("p")
			requestedPages = append(requestedPages, page)
			switch page {
			case "1":
				_, _ = w.Write([]byte(`{
					"success":true,
					"data":{"page":1,"page_size":100,"total":101,"items":[
						{"id":1,"type":1,"content":"充值金额: ¥50.000000 额度"}
					]}}
				`))
			case "2":
				_, _ = w.Write([]byte(`{
					"success":true,
					"data":{"page":2,"page_size":100,"total":101,"items":[
						{"id":2,"type":1,"content":"充值金额: ¥25.500000 额度"}
					]}}
				`))
			default:
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	amount, err := client.FetchRechargeAmount(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret", time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	require.Equal(t, 75.5, amount)
	require.Equal(t, []string{"1", "2"}, requestedPages)
}

func TestSupplierNewAPIClientRefreshTokenManually(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "old-access-token",
		RefreshToken: "old-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Minute),
		UserID:       42,
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "new_api_refresh=old-refresh-token", r.Header.Get("Cookie"))
		require.Equal(t, "http://"+r.Host, r.Header.Get("Origin"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"fresh-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	refreshed, err := client.RefreshToken(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.Equal(t, "fresh-access-token", refreshed.AccessToken)
	require.Equal(t, "old-refresh-token", refreshed.RefreshToken)
	require.Equal(t, refreshed, mustSupplierProviderCachedToken(t, cache, 42))
}

func TestSupplierNewAPIClientReauthenticateCookieSessionWithoutRefreshEndpoint(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		UserID:       42,
		CookieHeader: "session=stale-session",
	})
	var loginCalls atomic.Int32
	var refreshCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "fresh-session"})
			http.SetCookie(w, &http.Cookie{Name: "new_api_refresh", Value: "ignored-refresh"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"user":{"id":42}}}`))
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			t.Fatal("cookie session reauthentication must not call refresh endpoint")
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	provider.NewAPIAuthMode = SupplierNewAPIAuthModeCookieSession
	reauthenticated, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(context.Background(), provider, "secret")

	require.NoError(t, err)
	require.Equal(t, int32(1), loginCalls.Load())
	require.Equal(t, int32(0), refreshCalls.Load())
	require.Empty(t, reauthenticated.AccessToken)
	require.Empty(t, reauthenticated.RefreshToken)
	require.Equal(t, "session=fresh-session", reauthenticated.CookieHeader)
	require.Equal(t, reauthenticated, mustSupplierProviderCachedToken(t, cache, 42))
}

func mustSupplierProviderCachedToken(t *testing.T, cache *supplierSub2APIFakeTokenCache, providerID int64) SupplierProviderAuthToken {
	t.Helper()
	token, found, err := cache.Get(context.Background(), providerID)
	require.NoError(t, err)
	require.True(t, found)
	return token
}
func TestSupplierNewAPIClientRedactsRefreshTokenFromRefreshFailureErrorAndAudit(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	auditor := &supplierProviderAuthAuditorSpy{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/user/auth/refresh", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":false,"message":"refresh_token=unredacted-refresh"}`))
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	client.SetAuthAuditor(auditor)
	provider := supplierNewAPICacheTestProvider(server.URL)
	_, err := client.refreshSessionWithAudit(context.Background(), provider, supplierNewAPISession{
		UserID:       42,
		AccessToken:  "old-access-token",
		RefreshToken: "old-refresh-token",
	})

	require.Error(t, err)
	require.NotContains(t, err.Error(), "unredacted-refresh")
	auditor.mu.Lock()
	events := append([]SupplierProviderAuthEventInput(nil), auditor.events...)
	auditor.mu.Unlock()
	require.Len(t, events, 1)
	require.Equal(t, SupplierProviderAuthEventRefreshFailed, events[0].EventType)
	require.Error(t, events[0].Error)
	require.NotContains(t, events[0].Error.Error(), "unredacted-refresh")
	require.NotNil(t, events[0].Token)
	require.Empty(t, events[0].Token.RefreshToken)
}

func TestSupplierNewAPIClientRedactsNewAPIRefreshCookieFromRefreshFailureErrorAndAudit(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	auditor := &supplierProviderAuthAuditorSpy{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/user/auth/refresh", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":false,"message":"new_api_refresh=unredacted-new-api-refresh-cookie"}`))
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	client.SetAuthAuditor(auditor)
	provider := supplierNewAPICacheTestProvider(server.URL)
	_, err := client.refreshSessionWithAudit(context.Background(), provider, supplierNewAPISession{
		UserID:       42,
		AccessToken:  "old-access-token",
		RefreshToken: "old-refresh-token",
	})

	require.Error(t, err)
	require.NotContains(t, err.Error(), "unredacted-new-api-refresh-cookie")
	auditor.mu.Lock()
	events := append([]SupplierProviderAuthEventInput(nil), auditor.events...)
	auditor.mu.Unlock()
	require.Len(t, events, 1)
	require.Equal(t, SupplierProviderAuthEventRefreshFailed, events[0].EventType)
	require.Error(t, events[0].Error)
	require.NotContains(t, events[0].Error.Error(), "unredacted-new-api-refresh-cookie")
	require.NotNil(t, events[0].Token)
	require.Empty(t, events[0].Token.RefreshToken)
}
func TestSupplierNewAPIClientReusesSessionFromSharedTokenCache(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	var loginCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "cached-session"})
			http.SetCookie(w, &http.Cookie{Name: "new_api_refresh", Value: "cached-refresh"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"newapi-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Equal(t, "Bearer newapi-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)
	firstRegistry := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil)
	secondRegistry := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil)

	firstBalance, err := firstRegistry.FetchBalance(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, float64(1), firstBalance)
	secondBalance, err := secondRegistry.FetchBalance(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, float64(1), secondBalance)

	require.Equal(t, int32(1), loginCalls.Load())
	cache.mu.Lock()
	cachedToken := cache.tokens[provider.ID]
	setTTLs := append([]time.Duration(nil), cache.setTTLs...)
	cache.mu.Unlock()
	require.Equal(t, "newapi-token", cachedToken.AccessToken)
	require.Equal(t, "cached-refresh", cachedToken.RefreshToken)
	require.Equal(t, int64(42), cachedToken.UserID)
	require.Equal(t, "session=cached-session", cachedToken.CookieHeader)
	require.Equal(t, time.Unix(4102444800, 0), cachedToken.ExpiresAt)
	require.Len(t, setTTLs, 1)
}

func TestSupplierNewAPIClientUsesCookieOnlyLoginSession(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	var loginCalls atomic.Int32
	var balanceCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "cookie-session"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"user":{"id":42}}}`))
		case "/api/user/self":
			balanceCalls.Add(1)
			require.Empty(t, r.Header.Get("Authorization"))
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Equal(t, "session=cookie-session", r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)
	balance, err := client.FetchBalance(context.Background(), provider, "secret")

	require.NoError(t, err)
	require.Equal(t, float64(1), balance)
	require.Equal(t, int32(1), loginCalls.Load())
	require.Equal(t, int32(1), balanceCalls.Load())
	cache.mu.Lock()
	cachedToken := cache.tokens[42]
	cache.mu.Unlock()
	require.Empty(t, cachedToken.AccessToken)
	require.Empty(t, cachedToken.RefreshToken)
	require.Equal(t, "session=cookie-session", cachedToken.CookieHeader)
}

func TestSupplierNewAPIClientDeduplicatesLoginCookiesLikeBrowser(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	var balanceCookie string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "stale-session", MaxAge: -1, Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "fresh-session", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "theme", Value: "dark", Path: "/"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":42}}`))
		case "/api/user/self":
			balanceCookie = r.Header.Get("Cookie")
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			if balanceCookie != "session=fresh-session; theme=dark" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"success":false,"message":"Unauthorized, not logged in and no access token provided"}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	provider.NewAPIAuthMode = SupplierNewAPIAuthModeCookieSession
	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)
	balance, err := client.FetchBalance(context.Background(), provider, "secret")

	require.NoError(t, err)
	require.Equal(t, float64(1), balance)
	require.Equal(t, "session=fresh-session; theme=dark", balanceCookie)
	cache.mu.Lock()
	cachedToken := cache.tokens[42]
	cache.mu.Unlock()
	require.Equal(t, "session=fresh-session; theme=dark", cachedToken.CookieHeader)
}

func TestSupplierNewAPIClientReusesLegacySessionWithoutRefreshTokenUntilAPIRejects(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "expired-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(-time.Minute),
		UserID:       42,
		CookieHeader: "session=expired",
	})
	var loginCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"refreshed-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			// 时间已过期的缓存仍应直接复用，直到接口真正返回鉴权失败。
			require.Equal(t, "Bearer expired-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	balance, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.NoError(t, err)
	require.Equal(t, float64(1), balance)
	require.Equal(t, int32(0), loginCalls.Load())
	cache.mu.Lock()
	setCalls := cache.setCalls
	cache.mu.Unlock()
	require.Equal(t, 0, setCalls)
}

func TestSupplierNewAPIClientRefreshesNearExpiredCachedSession(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	refreshExpiresAt := time.Now().Add(30 * time.Minute).Truncate(time.Second)
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "old-access-token",
		RefreshToken: "old-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Minute),
		UserID:       42,
		CookieHeader: "session=legacy-session",
	})
	var refreshCalls atomic.Int32
	var loginCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			require.Equal(t, http.MethodPost, r.Method)
			require.Empty(t, r.Header.Get("Authorization"))
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Contains(t, r.Header.Get("Cookie"), "new_api_refresh=old-refresh-token")
			http.SetCookie(w, &http.Cookie{Name: "new_api_refresh", Value: "rotated-refresh-token"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"new-access-token","access_expires_at":` + strconv.FormatInt(refreshExpiresAt.Unix(), 10) + `,"user":{"id":42}}}`))
		case "/api/user/login":
			loginCalls.Add(1)
			t.Fatalf("不应在刷新成功时重新登录")
		case "/api/user/self":
			require.Equal(t, "Bearer new-access-token", r.Header.Get("Authorization"))
			require.Empty(t, r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	balance, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.NoError(t, err)
	require.Equal(t, float64(1), balance)
	require.Equal(t, int32(1), refreshCalls.Load())
	require.Equal(t, int32(0), loginCalls.Load())
	cache.mu.Lock()
	cachedToken := cache.tokens[42]
	setCalls := cache.setCalls
	cache.mu.Unlock()
	require.Equal(t, "new-access-token", cachedToken.AccessToken)
	require.Equal(t, "rotated-refresh-token", cachedToken.RefreshToken)
	require.Equal(t, refreshExpiresAt, cachedToken.ExpiresAt)
	require.Equal(t, 1, setCalls)
}

func TestSupplierNewAPIClientMarksReauthRequiredWhenRefreshFailsWithoutLogin(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "old-access-token",
		RefreshToken: "expired-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Minute),
		UserID:       42,
	})
	var refreshCalls atomic.Int32
	var loginCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			require.Contains(t, r.Header.Get("Cookie"), "new_api_refresh=expired-refresh-token")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"message":"refresh token expired"}`))
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"login-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.True(t, IsSupplierProviderReauthRequired(err))
	require.Equal(t, int32(1), refreshCalls.Load())
	require.Zero(t, loginCalls.Load())
	cache.mu.Lock()
	cachedToken := cache.tokens[42]
	deleteCalls := cache.deleteCalls
	cache.mu.Unlock()
	require.Equal(t, "old-access-token", cachedToken.AccessToken)
	require.Equal(t, "expired-refresh-token", cachedToken.RefreshToken)
	require.Zero(t, deleteCalls)
}

func TestSupplierNewAPIClientRefreshesAfterAuthFailureBeforeLogin(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "revoked-access-token",
		RefreshToken: "valid-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(30 * time.Minute),
		UserID:       42,
	})
	var refreshCalls atomic.Int32
	var loginCalls atomic.Int32
	var balanceCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			require.Equal(t, http.MethodPost, r.Method)
			require.Empty(t, r.Header.Get("Authorization"))
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Equal(t, "new_api_refresh=valid-refresh-token", r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"recovered-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/login":
			loginCalls.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "new_api_refresh", Value: "login-refresh-token"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"login-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			if balanceCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"success":false,"message":"unauthorized"}`))
				return
			}
			require.Equal(t, "Bearer recovered-access-token", r.Header.Get("Authorization"))
			require.Empty(t, r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	balance, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.NoError(t, err)
	require.Equal(t, float64(1), balance)
	require.Equal(t, int32(1), refreshCalls.Load())
	require.Equal(t, int32(0), loginCalls.Load())
	require.Equal(t, int32(2), balanceCalls.Load())
	cache.mu.Lock()
	cachedToken := cache.tokens[42]
	cache.mu.Unlock()
	require.Equal(t, "recovered-access-token", cachedToken.AccessToken)
}

func TestSupplierNewAPIClientRefreshesGroupsAfterAuthFailureBeforeLogin(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "revoked-access-token",
		RefreshToken: "valid-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(30 * time.Minute),
		UserID:       42,
	})
	var refreshCalls atomic.Int32
	var loginCalls atomic.Int32
	var groupCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			require.Equal(t, "new_api_refresh=valid-refresh-token", r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"recovered-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/login":
			loginCalls.Add(1)
			t.Errorf("unexpected login after session refresh")
		case "/api/group/":
			if groupCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"success":false,"message":"unauthorized"}`))
				return
			}
			require.Equal(t, "Bearer recovered-access-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"default":{"id":1,"ratio":1,"status":1}}}`))
		case "/api/channel/":
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[],"total":0}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	provider.GroupsURL = "/api/group/"
	groups, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchGroups(
		context.Background(), provider, "secret",
	)

	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Equal(t, int32(1), refreshCalls.Load())
	require.Equal(t, int32(0), loginCalls.Load())
	require.Equal(t, int32(2), groupCalls.Load())
}
func TestSupplierNewAPIClientMarksReauthRequiredWithoutDeletingSessionAfterUnauthorized(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "cached-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(20 * time.Minute),
		UserID:      42,
	})
	var loginCalls atomic.Int32
	var balanceCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"refreshed-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			balanceCalls.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"message":"unauthorized"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.True(t, IsSupplierProviderReauthRequired(err))
	require.Zero(t, loginCalls.Load())
	require.Equal(t, int32(1), balanceCalls.Load())
	cache.mu.Lock()
	deleteCalls := cache.deleteCalls
	cachedToken, found := cache.tokens[42]
	cache.mu.Unlock()
	require.Zero(t, deleteCalls)
	require.True(t, found)
	require.Equal(t, "cached-token", cachedToken.AccessToken)
}

func TestSupplierNewAPIClientKeepsSessionWhenUpstreamRejectsWithInsufficientPrivilege(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "cached-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(20 * time.Minute),
		UserID:      42,
	})
	var loginCalls, balanceCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"fresh-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			balanceCalls.Add(1)
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"code":"AUTH_INSUFFICIENT_PRIVILEGE","message":"Unauthorized, insufficient privileges","success":false}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.False(t, IsSupplierProviderAuthFailure(err))
	require.Equal(t, int32(1), balanceCalls.Load())
	require.Equal(t, int32(0), loginCalls.Load())
	cache.mu.Lock()
	deleteCalls := cache.deleteCalls
	cache.mu.Unlock()
	require.Equal(t, 0, deleteCalls)
}

func supplierNewAPITestAccessToken(sessionID string) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sid":"` + sessionID + `"}`))
	return "header." + payload + ".signature"
}

func TestSupplierNewAPIClientReauthenticateRevokesPreviousUpstreamSession(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-1"))
	var loginCalls atomic.Int32
	var revoked []string
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/user/login":
			sessionID := "sess-" + strconv.Itoa(int(loginCalls.Add(1))+1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"` + supplierNewAPITestAccessToken(sessionID) + `","access_expires_at":4102444800,"user":{"id":42}}}`))
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/user/sessions/"):
			mu.Lock()
			revoked = append(revoked, strings.TrimPrefix(r.URL.Path, "/api/user/sessions/"))
			mu.Unlock()
			_, _ = w.Write([]byte(`{"success":true,"data":{"revoked_sid":"ok"}}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.NoError(t, err)
	require.Equal(t, int32(1), loginCalls.Load())
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []string{"sess-1"}, revoked)
	require.Equal(t, "sess-2", mustSupplierProviderCachedToken(t, cache, 42).SessionID)
}

func TestSupplierNewAPIClientReauthenticateRevokesPreviousUpstreamSessionInCookieSessionMode(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		UserID:       42,
		SessionID:    "cookie-sess-1",
		CookieHeader: "session=cookie-sess-1",
	})
	var loginCalls atomic.Int32
	var revoked []string
	var revokedAuth []string
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/user/login":
			sessionID := "cookie-sess-" + strconv.Itoa(int(loginCalls.Add(1))+1)
			http.SetCookie(w, &http.Cookie{Name: "session", Value: sessionID})
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"` + supplierNewAPITestAccessToken(sessionID) + `","access_expires_at":4102444800,"user":{"id":42}}}`))
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/user/sessions/"):
			mu.Lock()
			revoked = append(revoked, strings.TrimPrefix(r.URL.Path, "/api/user/sessions/"))
			revokedAuth = append(revokedAuth, r.Header.Get("Cookie")+"|"+r.Header.Get("Authorization"))
			mu.Unlock()
			_, _ = w.Write([]byte(`{"success":true,"data":{"revoked_sid":"ok"}}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	provider.NewAPIAuthMode = SupplierNewAPIAuthModeCookieSession
	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(context.Background(), provider, "secret")

	require.NoError(t, err)
	require.Equal(t, int32(1), loginCalls.Load())
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []string{"cookie-sess-1"}, revoked)
	require.Equal(t, []string{"session=cookie-sess-1|"}, revokedAuth)
	cached := mustSupplierProviderCachedToken(t, cache, 42)
	require.Equal(t, "cookie-sess-2", cached.SessionID)
	require.Empty(t, cached.AccessToken)
}

func TestSupplierNewAPIClientMarksFinalUnauthorizedAsReauthRequired(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "cached-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(20 * time.Minute),
		UserID:      42,
	})
	var loginCalls atomic.Int32
	var balanceCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"refreshed-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/self":
			balanceCalls.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"message":"unauthorized"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil).FetchBalance(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.True(t, IsSupplierProviderReauthRequired(err))
	require.False(t, IsSupplierProviderAuthFailure(err))
	require.Zero(t, loginCalls.Load())
	require.Equal(t, int32(1), balanceCalls.Load())
}

func TestSupplierNewAPIClientKeepsSessionAndMarksReauthRequiredForAccountsAndGroups(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		fetch func(*SupplierNewAPIClient, context.Context, *SupplierProvider) error
	}{
		{
			name: "accounts",
			path: defaultSupplierNewAPIKeysPath,
			fetch: func(client *SupplierNewAPIClient, ctx context.Context, provider *SupplierProvider) error {
				_, err := client.FetchAccounts(ctx, provider, "secret")
				return err
			},
		},
		{
			name: "groups",
			path: defaultSupplierNewAPIGroupsPath,
			fetch: func(client *SupplierNewAPIClient, ctx context.Context, provider *SupplierProvider) error {
				_, err := client.FetchGroups(ctx, provider, "secret")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := newSupplierSub2APIFakeTokenCache()
			cache.preload(42, SupplierProviderAuthToken{
				AccessToken:  "cached-token",
				RefreshToken: "old-refresh-token",
				TokenType:    "Bearer",
				ExpiresAt:    time.Now().Add(20 * time.Minute),
				UserID:       42,
			})
			var refreshCalls atomic.Int32
			var requestCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case defaultSupplierNewAPIRefreshPath:
					refreshCalls.Add(1)
					_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"fresh-token","access_expires_at":4102444800,"user":{"id":42}}}`))
				case tt.path:
					requestCalls.Add(1)
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = w.Write([]byte(`{"success":false,"message":"unauthorized"}`))
				default:
					t.Fatalf("unexpected path %s", r.URL.Path)
				}
			}))
			defer server.Close()

			provider := supplierNewAPICacheTestProvider(server.URL)
			if tt.name == "groups" {
				provider.GroupsURL = defaultSupplierNewAPIGroupsPath
			}
			err := tt.fetch(NewSupplierNewAPIClient(server.Client(), cache, nil), context.Background(), provider)

			require.Error(t, err)
			require.True(t, IsSupplierProviderReauthRequired(err))
			require.Equal(t, int32(1), refreshCalls.Load())
			require.Equal(t, int32(2), requestCalls.Load())
			cache.mu.Lock()
			deleteCalls := cache.deleteCalls
			cachedToken, found := cache.tokens[42]
			cache.mu.Unlock()
			require.Zero(t, deleteCalls)
			require.True(t, found)
			require.Equal(t, "fresh-token", cachedToken.AccessToken)
		})
	}
}

func TestSupplierNewAPIClientMarksLoginCredentialFailureAsAuthFailure(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"message":"invalid username or password"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.True(t, IsSupplierProviderAuthFailure(err))
}

func TestSupplierNewAPIClientTreatsSessionIssuanceLimitAsNonAuthFailure(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/user/login" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"AUTH_SESSION_ISSUANCE_LIMIT","message":"Too Many Requests","success":false}`))
			return
		}
		t.Fatalf("unexpected path %s", r.URL.Path)
	}))
	defer server.Close()

	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.False(t, IsSupplierProviderAuthFailure(err))
	require.False(t, IsSupplierProviderReauthRequired(err))
	require.Contains(t, err.Error(), "AUTH_SESSION_ISSUANCE_LIMIT")
	require.Contains(t, err.Error(), "登录会话签发次数")
	require.NotContains(t, err.Error(), "supplier sub2api")
}

func TestSupplierNewAPIClientDoesNotTreatNonAuthLoginHTTPFailureAsAuthFailure(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/user/login" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"success":false,"message":"Turnstile token is empty"}`))
			return
		}
		t.Fatalf("unexpected path %s", r.URL.Path)
	}))
	defer server.Close()

	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).Reauthenticate(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret",
	)

	require.Error(t, err)
	require.False(t, IsSupplierProviderAuthFailure(err))
}

func TestSupplierNewAPIClientUsesSharedLoginLockForRefresh(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "old-access-token",
		RefreshToken: "old-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Minute),
		UserID:       42,
	})
	refreshExpiresAt := time.Now().Add(30 * time.Minute).Truncate(time.Second)
	var refreshCalls atomic.Int32
	var loginCalls atomic.Int32
	refreshStarted := make(chan struct{}, 2)
	releaseRefresh := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			require.Equal(t, "new_api_refresh=old-refresh-token", r.Header.Get("Cookie"))
			refreshStarted <- struct{}{}
			<-releaseRefresh
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"new-access-token","access_expires_at":` + strconv.FormatInt(refreshExpiresAt.Unix(), 10) + `,"user":{"id":42}}}`))
		case "/api/user/login":
			loginCalls.Add(1)
			t.Errorf("unexpected login after session refresh")
		case "/api/user/self":
			require.Equal(t, "Bearer new-access-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	firstRegistry := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil)
	secondRegistry := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil)
	results := make(chan error, 2)
	var waitGroup sync.WaitGroup
	waitGroup.Add(2)
	go func() {
		defer waitGroup.Done()
		_, err := firstRegistry.FetchBalance(context.Background(), provider, "secret")
		results <- err
	}()
	select {
	case <-refreshStarted:
	case <-time.After(time.Second):
		t.Fatal("the first session refresh did not start")
	}
	go func() {
		defer waitGroup.Done()
		_, err := secondRegistry.FetchBalance(context.Background(), provider, "secret")
		results <- err
	}()

	secondRefreshStarted := false
	select {
	case <-refreshStarted:
		secondRefreshStarted = true
	case <-time.After(500 * time.Millisecond):
	}
	close(releaseRefresh)
	waitGroup.Wait()
	close(results)
	for err := range results {
		require.NoError(t, err)
	}
	require.False(t, secondRefreshStarted)
	require.Equal(t, int32(1), refreshCalls.Load())
	require.Equal(t, int32(0), loginCalls.Load())
}
func TestSupplierNewAPIClientReauthenticateUsesSharedLoginLock(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	var loginCalls atomic.Int32
	loginStarted := make(chan struct{}, 2)
	releaseLogin := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			loginStarted <- struct{}{}
			<-releaseLogin
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"lock-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	first := NewSupplierNewAPIClient(server.Client(), cache, nil)
	second := NewSupplierNewAPIClient(server.Client(), cache, nil)
	firstErr := make(chan error, 1)
	go func() {
		_, err := first.Reauthenticate(context.Background(), provider, "secret")
		firstErr <- err
	}()
	select {
	case <-loginStarted:
	case <-time.After(time.Second):
		t.Fatal("first NewAPI login did not start")
	}

	_, secondErr := second.Reauthenticate(context.Background(), provider, "secret")
	require.Error(t, secondErr)
	require.Contains(t, secondErr.Error(), "already running")
	select {
	case <-loginStarted:
		t.Fatal("second NewAPI login must not start while the lock is held")
	default:
	}
	require.Equal(t, int32(1), loginCalls.Load())

	close(releaseLogin)
	require.NoError(t, <-firstErr)
	require.Equal(t, int32(1), loginCalls.Load())
}

func TestSupplierNewAPIClientFetchesAndParsesProviderData(t *testing.T) {
	var loginCalls int
	var accountCalls int
	var groupCalls int
	var balanceCalls int
	var costCalls int
	day := time.Date(2026, 6, 17, 12, 0, 0, 0, time.FixedZone("CST", 8*60*60))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls++
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":42}}`))
		case "/api/token/":
			accountCalls++
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Contains(t, r.Header.Get("Cookie"), "session=abc")
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[
				{"id":101,"name":"key-1","group":"VIP","status":1,"key":"sk-secret-must-not-return"},
				{"id":102,"name":"key-2","group":"trial","status":2}
			]}}`))
		case "/api/group/":
			groupCalls++
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Contains(t, r.Header.Get("Cookie"), "session=abc")
			_, _ = w.Write([]byte(`{"success":true,"data":{
				"VIP":{"id":7,"ratio":"3.25"},
				"Trial":{"id":8,"ratio":0.75},
				"Archive":{"id":9,"ratio":1.0,"status":"disabled"}
			}}`))
		case "/api/channel/":
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[],"total":0}}`))
		case "/api/user/self":
			balanceCalls++
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Contains(t, r.Header.Get("Cookie"), "session=abc")
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":9402397}}`))
		case "/api/log/self/stat":
			costCalls++
			require.Equal(t, "1781625600", r.URL.Query().Get("start_timestamp"))
			require.Equal(t, "1781711999", r.URL.Query().Get("end_timestamp"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":1306899}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := &SupplierProvider{
		ID:                42,
		Code:              "supplier-newapi",
		Name:              "NewAPI main",
		ProviderType:      "newapi",
		BaseURL:           server.URL,
		LoginURL:          "/api/user/login",
		APIKeysURL:        "/api/token/",
		GroupsURL:         "/api/group/",
		BalanceURL:        "/api/user/self",
		UsageCostURL:      "/api/log/self/stat?type=0&token_name=&model_name=&start_timestamp={start_timestamp}&end_timestamp={end_timestamp}&group=",
		Username:          "root",
		AccountNamePrefix: "ignored-prefix",
	}
	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil)
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)

	accounts, err := client.FetchAccounts(context.Background(), provider, "secret")
	require.NoError(t, err)
	// Key 取上游 token id（改名不变），Name 才是可改的密钥名。
	require.Equal(t, []SupplierProviderRemoteAccount{{
		Key:            "101",
		Name:           "key-1",
		Status:         "active",
		GroupKey:       "7",
		GroupName:      "VIP",
		RateMultiplier: 3.25,
		RawStatus:      "1",
	}, {
		Key:            "102",
		Name:           "key-2",
		Status:         "disabled",
		GroupKey:       "8",
		GroupName:      "trial",
		RateMultiplier: 0.75,
		RawStatus:      "2",
	}}, accounts)
	for _, account := range accounts {
		require.NotContains(t, strings.ToLower(account.Key), "sk-secret")
	}

	groups, err := client.FetchGroups(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, []SupplierProviderRemoteGroup{{
		Key:            "8",
		Name:           "Trial",
		RateMultiplier: 0.75,
		RawStatus:      "",
	}, {
		Key:            "7",
		Name:           "VIP",
		RateMultiplier: 3.25,
		RawStatus:      "",
	}}, groups)

	balance, err := client.FetchBalance(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, 18.804794, balance)

	cost, err := client.FetchCost(context.Background(), provider, "secret", day)
	require.NoError(t, err)
	require.Equal(t, 2.613798, cost)
	require.Equal(t, 1, loginCalls)
	require.Equal(t, 1, accountCalls)
	require.Equal(t, 2, groupCalls)
	require.Equal(t, 1, balanceCalls)
	require.Equal(t, 1, costCalls)
}

func TestSupplierNewAPIClientAddsDefaultPaginationToAccountsURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":42}}`))
		case "/api/token/":
			require.Equal(t, "1", r.URL.Query().Get("p"))
			require.Equal(t, "100", r.URL.Query().Get("size"))
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Contains(t, r.Header.Get("Cookie"), "session=abc")
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[{"name":"key-1","group":"VIP","status":1}]}}`))
		case "/api/group/":
			_, _ = w.Write([]byte(`{"success":true,"data":{"VIP":{"id":7,"ratio":1}}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := &SupplierProvider{
		ID:             42,
		Code:           "supplier-newapi-pagination",
		ProviderType:   "newapi",
		BaseURL:        server.URL,
		LoginURL:       "/api/user/login",
		APIKeysURL:     "/api/token/",
		GroupsURL:      "/api/group/",
		Username:       "root",
		NewAPIAuthMode: SupplierNewAPIAuthModeCookieSession,
	}
	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil)
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)

	accounts, err := client.FetchAccounts(context.Background(), provider, "secret")

	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, "key-1", accounts[0].Name)
}

func TestSupplierNewAPIClientKeepsAccountsWithUnmatchedGroups(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":42}}`))
		case "/api/token/":
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[
				{"id":201,"name":"vip-key","group":"VIP","status":1},
				{"id":202,"name":"archive-key","group":"Archive","status":1},
				{"id":203,"name":"unknown-group-key","group":" Unknown  Group ","status":1},
				{"id":204,"name":"ungrouped-key","group":"","status":1}
			]}}`))
		case "/api/group/":
			_, _ = w.Write([]byte(`{"success":true,"data":{
				"VIP":{"id":7,"ratio":"3.25"},
				"Archive":{"id":9,"ratio":1.0,"status":"disabled"}
			}}`))
		case "/api/channel/":
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[],"total":0}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := &SupplierProvider{
		ID:             42,
		Code:           "supplier-newapi-unmatched-group",
		ProviderType:   "newapi",
		BaseURL:        server.URL,
		LoginURL:       "/api/user/login",
		APIKeysURL:     "/api/token/",
		GroupsURL:      "/api/group/",
		Username:       "root",
		NewAPIAuthMode: SupplierNewAPIAuthModeCookieSession,
	}
	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil)
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)

	accounts, err := client.FetchAccounts(context.Background(), provider, "secret")
	require.NoError(t, err)
	// 分组被停用、未知或为空时也不能丢密钥，否则会被 ReplaceAccounts 误判成上游已删除。
	require.Equal(t, []SupplierProviderRemoteAccount{{
		Key:            "201",
		Name:           "vip-key",
		Status:         "active",
		GroupKey:       "7",
		GroupName:      "VIP",
		RateMultiplier: 3.25,
		RawStatus:      "1",
	}, {
		Key:            "202",
		Name:           "archive-key",
		Status:         "active",
		GroupKey:       "archive",
		GroupName:      "Archive",
		RateMultiplier: 0,
		RawStatus:      "1",
	}, {
		Key:            "203",
		Name:           "unknown-group-key",
		Status:         "active",
		GroupKey:       "unknown group",
		GroupName:      "Unknown  Group",
		RateMultiplier: 0,
		RawStatus:      "1",
	}, {
		Key:            "204",
		Name:           "ungrouped-key",
		Status:         "active",
		GroupKey:       "",
		GroupName:      "",
		RateMultiplier: 0,
		RawStatus:      "1",
	}}, accounts)

	// 停用分组仍不进入分组列表（分组列表口径不变）。
	groups, err := client.FetchGroups(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, []SupplierProviderRemoteGroup{{
		Key:            "7",
		Name:           "VIP",
		RateMultiplier: 3.25,
	}}, groups)
}

func TestSupplierNewAPISafeLogPathKeepsPaginationAndRedactsOtherQuery(t *testing.T) {
	require.Equal(t, "/api/token/?p=1&size=10", supplierNewAPISafeLogPath("/api/token/?p=1&size=10"))
	require.Equal(t, "/api/token/?p=1&size=10&[redacted]", supplierNewAPISafeLogPath("/api/token/?turnstile=secret&p=1&size=10"))
	require.Equal(t, "/api/user/login?[redacted]", supplierNewAPISafeLogPath("/api/user/login?turnstile=secret"))
}

func TestSupplierNewAPIClientTestEndpointRefreshesAfterAuthFailureBeforeLogin(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "revoked-access-token",
		RefreshToken: "valid-refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(30 * time.Minute),
		UserID:       42,
	})
	var refreshCalls atomic.Int32
	var loginCalls atomic.Int32
	var balanceCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/auth/refresh":
			refreshCalls.Add(1)
			require.Equal(t, "new_api_refresh=valid-refresh-token", r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"recovered-access-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/login":
			loginCalls.Add(1)
			t.Fatal("refresh succeeds, so endpoint test must not fall back to password login")
		case "/api/user/self":
			if balanceCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"success":false,"message":"unauthorized"}`))
				return
			}
			require.Equal(t, "Bearer recovered-access-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	result, err := NewSupplierNewAPIClient(server.Client(), cache, nil).TestEndpoint(
		context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret", SupplierSyncScopeBalance,
	)

	require.NoError(t, err)
	require.Empty(t, result.Error)
	require.Equal(t, http.StatusOK, result.HTTPStatus)
	require.Equal(t, int32(1), refreshCalls.Load())
	require.Equal(t, int32(0), loginCalls.Load())
	require.Equal(t, int32(2), balanceCalls.Load())
}
func TestSupplierNewAPIClientTestEndpointCountsAccountsWithoutGroupsPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"id":42}}`))
		case "/api/token/":
			require.Equal(t, "1", r.URL.Query().Get("p"))
			require.Equal(t, "100", r.URL.Query().Get("size"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"items":[
				{"name":"key-1","group":"VIP"},
				{"name":"key-2","group":"Trial"}
			]}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := &SupplierProvider{
		ID:           42,
		Code:         "supplier-newapi",
		ProviderType: "newapi",
		BaseURL:      server.URL,
		LoginURL:     "/api/user/login",
		APIKeysURL:   "/api/token/",
		Username:     "root",
	}
	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil)
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)

	result, err := client.TestEndpoint(context.Background(), provider, "secret", SupplierSyncScopeAccounts)

	require.NoError(t, err)
	require.Empty(t, result.ParseError)
	require.Equal(t, map[string]any{
		"count": 2,
		"items": []map[string]string{
			{"name": "key-1", "group": "VIP"},
			{"name": "key-2", "group": "Trial"},
		},
	}, result.ParsedData)
}

func TestSupplierNewAPIClientAcceptsNestedUserIDFromTurnstileLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			require.Equal(t, "turnstile-token", r.URL.Query().Get("turnstile"))
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"user":{"id":42}}}`))
		case "/api/user/self":
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			require.Contains(t, r.Header.Get("Cookie"), "session=abc")
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := &SupplierProvider{
		ID:               42,
		Code:             "supplier-newapi-turnstile",
		ProviderType:     "newapi",
		BaseURL:          server.URL,
		LoginURL:         "/api/user/login",
		BalanceURL:       "/api/user/self",
		Username:         "root",
		TurnstileEnabled: true,
	}
	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), supplierTurnstileSolverStub{token: "turnstile-token"})
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)
	balance, err := client.FetchBalance(context.Background(), provider, "secret")

	require.NoError(t, err)
	require.Equal(t, float64(1), balance)
}

func TestSupplierNewAPIClientUsesAccessTokenFromTurnstileLogin(t *testing.T) {
	var loginCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls++
			require.Equal(t, "turnstile-token", r.URL.Query().Get("turnstile"))
			http.SetCookie(w, &http.Cookie{Name: "new_api_refresh", Value: "refresh-token"})
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"jwt-token","access_expires_at":1800000000,"session":{"sid":"sess-1"},"user":{"id":42}}}`))
		case "/api/user/self":
			require.Equal(t, "Bearer jwt-token", r.Header.Get("Authorization"))
			require.Empty(t, r.Header.Get("Cookie"))
			require.Equal(t, "42", r.Header.Get("New-Api-User"))
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":500000}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := &SupplierProvider{
		ID:               42,
		Code:             "supplier-newapi-access-token",
		ProviderType:     "newapi",
		BaseURL:          server.URL,
		LoginURL:         "/api/user/login",
		BalanceURL:       "/api/user/self",
		Username:         "root",
		TurnstileEnabled: true,
	}
	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), supplierTurnstileSolverStub{token: "turnstile-token"})
	_, err := client.Reauthenticate(context.Background(), provider, "secret")
	require.NoError(t, err)

	firstBalance, err := client.FetchBalance(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, float64(1), firstBalance)
	secondBalance, err := client.FetchBalance(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, float64(1), secondBalance)
	require.Equal(t, 1, loginCalls)
}

func TestSupplierNewAPIClientSendsOwnOriginWhenRefreshing(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, defaultSupplierNewAPIRefreshPath, r.URL.Path)
		require.Equal(t, server.URL, r.Header.Get("Origin"))
		require.Equal(t, "new_api_refresh=refresh-token", r.Header.Get("Cookie"))
		_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), nil, nil)
	raw, status, _, err := client.doRefresh(context.Background(), &SupplierProvider{BaseURL: server.URL}, 42, "refresh-token")

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.JSONEq(t, `{"success":true,"data":{}}`, string(raw))
}

func TestParseSupplierNewAPIRechargeRecordsParsesAmountAndTimestamp(t *testing.T) {
	raw := []byte(`{"success":true,"data":{"total":1,"items":[{"id":3,"created_at":1787056759,"type":1,"content":"充值金额: ¥50.000000 额度","request_id":"req-3"}]}}`)

	records, total, _, err := parseSupplierNewAPIRechargeRecords(raw, time.Date(2026, 8, 18, 0, 0, 0, 0, time.FixedZone("CST", 8*3600)), time.Date(2026, 8, 18, 23, 59, 59, 0, time.FixedZone("CST", 8*3600)))

	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, records, 1)
	require.Equal(t, "3", records[0].ExternalID)
	require.Equal(t, "req-3", records[0].ExternalCode)
	require.Equal(t, 50.0, records[0].Amount)
	require.Equal(t, "online", records[0].RechargeType)
}

func supplierNewAPITestStoredToken(sessionID string) SupplierProviderAuthToken {
	return SupplierProviderAuthToken{
		UserID:      42,
		AccessToken: supplierNewAPITestAccessToken(sessionID),
		SessionID:   sessionID,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
}

func TestSupplierNewAPIClientListsUpstreamSessions(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.Equal(t, http.MethodGet, r.Method)
		requestedPath = r.URL.Path
		_, _ = w.Write([]byte(`{"success":true,"data":[{"sid":"sess-a"},{"sid":"sess-b"},{"sid":"sess-current"}]}`))
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		ListUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.True(t, summary.Supported)
	require.Equal(t, 3, summary.Count)
	require.Equal(t, "/api/user/sessions", requestedPath)
}

func TestSupplierNewAPIClientListsUpstreamSessionDetails(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[` +
			`{"sid":"sess-current","status":"active","login_method":"password","ip":"10.0.0.1","user_agent":"curl/8","created_at":1755000000,"last_active_at":1755000600,"expires_at":1757600000},` +
			`{"sid":"sess-residual","status":"active","login_method":"password","ip":"10.0.0.2","user_agent":"Mozilla/5.0","created_at":1754000000,"last_active_at":1754000100,"expires_at":0}` +
			`]}`))
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		ListUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.True(t, summary.Supported)
	require.Equal(t, 2, summary.Count)
	require.Len(t, summary.Sessions, 2)

	current := summary.Sessions[0]
	require.Equal(t, "sess-current", current.SID)
	require.True(t, current.Current)
	require.Equal(t, "active", current.Status)
	require.Equal(t, "password", current.LoginMethod)
	require.Equal(t, "10.0.0.1", current.IP)
	require.Equal(t, "curl/8", current.UserAgent)
	require.Equal(t, time.Unix(1755000000, 0).UTC(), current.CreatedAt)
	require.Equal(t, time.Unix(1755000600, 0).UTC(), current.LastActiveAt)
	require.Equal(t, time.Unix(1757600000, 0).UTC(), current.ExpiresAt)

	residual := summary.Sessions[1]
	require.Equal(t, "sess-residual", residual.SID)
	require.False(t, residual.Current)
	require.Equal(t, "10.0.0.2", residual.IP)
	// 上游用 0 表示未提供时间，必须转成零值时间而不是 1970 年。
	require.True(t, residual.ExpiresAt.IsZero())
}

func TestSupplierNewAPIClientMarksCurrentUpstreamSessionBySIDNotOrder(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 故意把当前会话放在列表末尾，验证标记依据是 sid 比对而不是列表顺序。
		_, _ = w.Write([]byte(`{"success":true,"data":[{"sid":"sess-a"},{"sid":"sess-b"},{"sid":"sess-current"}]}`))
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		ListUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.Len(t, summary.Sessions, 3)
	require.False(t, summary.Sessions[0].Current)
	require.False(t, summary.Sessions[1].Current)
	require.True(t, summary.Sessions[2].Current)
}

func TestSupplierNewAPIClientListsUpstreamSessionsWithoutStoredSession(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"success":true,"data":[]}`))
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil).
		ListUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.True(t, summary.Supported)
	require.Zero(t, summary.Count)
	// 关键：这个 0 必须伴随 CredentialAvailable=false。否则本地凭据丢失时，
	// 界面会把「读不到上游」显示成「上游没有残留会话」，把用户带偏。
	require.False(t, summary.CredentialAvailable)
	// 没有本地会话时不应为了统计而触发上游登录。
	require.Equal(t, int32(0), calls.Load())
}

func TestSupplierNewAPIClientListsUpstreamSessionsWithLoginWhenCredentialMissing(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	var loginCalls, sessionCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"` + supplierNewAPITestAccessToken("sess-fresh") + `","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/sessions":
			sessionCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":[{"sid":"sess-fresh"},{"sid":"sess-residual"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		ListUpstreamSessionsWithLogin(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret")

	require.NoError(t, err)
	require.True(t, summary.Supported)
	require.True(t, summary.CredentialAvailable)
	require.Equal(t, 2, summary.Count)
	require.Equal(t, int32(1), loginCalls.Load())
	require.Equal(t, int32(1), sessionCalls.Load())
	// 登录后新会话必须被识别为当前会话，否则会被界面误判成残留会话。
	require.True(t, summary.Sessions[0].Current)
	require.False(t, summary.Sessions[1].Current)
}

func TestSupplierNewAPIClientListsUpstreamSessionsWithLoginReusesStoredCredential(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	var loginCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			loginCalls.Add(1)
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"` + supplierNewAPITestAccessToken("sess-new") + `","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/user/sessions":
			_, _ = w.Write([]byte(`{"success":true,"data":[{"sid":"sess-current"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		ListUpstreamSessionsWithLogin(context.Background(), supplierNewAPICacheTestProvider(server.URL), "secret")

	require.NoError(t, err)
	require.True(t, summary.CredentialAvailable)
	require.Equal(t, 1, summary.Count)
	require.True(t, summary.Sessions[0].Current)
	// 本地已有可用凭据时必须直接复用，绝不能因为一次查询而多出一条上游会话。
	require.Zero(t, loginCalls.Load())
}

func TestSupplierNewAPIClientListsUpstreamSessionsWithLoginRequiresPassword(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"success":true,"data":[]}`))
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil).
		ListUpstreamSessionsWithLogin(context.Background(), supplierNewAPICacheTestProvider(server.URL), "   ")

	require.NoError(t, err)
	// 没有密码就没法登录，只能如实回答「查不了」，不能凭空发请求也不能谎报 0 条。
	require.False(t, summary.CredentialAvailable)
	require.Zero(t, summary.Count)
	require.Equal(t, int32(0), calls.Load())
}

func TestSupplierNewAPIClientReportsUpstreamSessionManagementUnsupported(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// 老版本 New API 没有会话管理接口。
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"success":false,"message":"not found"}`))
	}))
	defer server.Close()

	summary, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		ListUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.False(t, summary.Supported)
	require.Zero(t, summary.Count)
}

func TestSupplierNewAPIClientRevokesOtherUpstreamSessions(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.Equal(t, http.MethodPost, r.Method)
		requestedPath = r.URL.Path
		_, _ = w.Write([]byte(`{"success":true,"data":{"revoked_count":4}}`))
	}))
	defer server.Close()

	revoked, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		RevokeOtherUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.NoError(t, err)
	require.Equal(t, 4, revoked)
	require.Equal(t, "/api/user/sessions/revoke-others", requestedPath)
}

func TestSupplierNewAPIClientRevokeOtherUpstreamSessionsRequiresStoredSession(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"success":true,"data":{"revoked_count":1}}`))
	}))
	defer server.Close()

	_, err := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil).
		RevokeOtherUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.ErrorIs(t, err, ErrSupplierProviderUpstreamSessionUnavailable)
	require.Equal(t, int32(0), calls.Load())
}

func TestSupplierNewAPIClientRevokeOtherUpstreamSessionsReportsUnsupported(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, supplierNewAPITestStoredToken("sess-current"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"success":false,"message":"not found"}`))
	}))
	defer server.Close()

	_, err := NewSupplierNewAPIClient(server.Client(), cache, nil).
		RevokeOtherUpstreamSessions(context.Background(), supplierNewAPICacheTestProvider(server.URL))

	require.ErrorIs(t, err, ErrSupplierProviderUpstreamSessionUnsupported)
}

func TestSupplierNewAPIClientSkipsRevokeWhenSessionIDUnavailable(t *testing.T) {
	var deleteCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deleteCalls.Add(1)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), newSupplierSub2APIFakeTokenCache(), nil)
	// 持有凭据但拿不到 SessionID 时无法吊销，必须直接跳过而不是发一个注定失败的请求。
	client.revokeUpstreamSession(context.Background(), supplierNewAPICacheTestProvider(server.URL), supplierNewAPISession{
		UserID:      42,
		AccessToken: supplierNewAPITestAccessToken("sess-unknown"),
		SessionID:   "",
	})

	require.Equal(t, int32(0), deleteCalls.Load())
}
