package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseSupplierNewAPIChannelPlatforms(t *testing.T) {
	payload := []byte(`{
		"success": true,
		"message": "",
		"data": {
			"total": 5,
			"items": [
				{"id": 1, "type": 14, "group": "Claude-AWSQ,default", "status": 1, "key": ""},
				{"id": 2, "type": 1, "group": "codex-Pro", "status": 1},
				{"id": 3, "type": "Gemini", "group": "Gemini-Ai Studio", "status": 1},
				{"id": 4, "type": 14, "group": "codex-Pro", "status": 0},
				{"id": 5, "type": 59, "group": "Sub2API-Passthrough", "status": 1}
			]
		}
	}`)
	items, total, err := parseSupplierNewAPIChannelPlatforms(payload)
	require.NoError(t, err)
	require.Equal(t, 5, total)
	require.Equal(t, []supplierNewAPIChannelPlatformItem{
		{Groups: []string{"Claude-AWSQ", "default"}, Platform: PlatformAnthropic},
		{Groups: []string{"codex-Pro"}, Platform: PlatformOpenAI},
		{Groups: []string{"Gemini-Ai Studio"}, Platform: PlatformGemini},
	}, items)
}

func TestSupplierNewAPIClientFetchChannelGroupPlatforms(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "access-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(30 * time.Minute),
		UserID:      42,
	})
	var channelPages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/channel/":
			channelPages = append(channelPages, r.URL.Query().Get("p"))
			switch r.URL.Query().Get("p") {
			case "1":
				_, _ = w.Write([]byte(`{"success":true,"data":{"total":101,"items":[
					{"type":14,"group":"Claude-AWSQ","status":1},
					{"type":14,"group":"Mixed","status":1}
				]}}`))
			case "2":
				_, _ = w.Write([]byte(`{"success":true,"data":{"total":101,"items":[
					{"type":1,"group":"Mixed","status":1},
					{"type":48,"group":"Grok","status":1}
				]}}`))
			default:
				t.Fatalf("unexpected page %s", r.URL.Query().Get("page"))
			}
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	platforms, err := client.FetchChannelGroupPlatforms(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, []string{"1", "2"}, channelPages)
	require.Equal(t, map[string]string{
		"Claude-AWSQ": PlatformAnthropic,
		"Grok":        PlatformGrok,
	}, platforms)
	// Mixed 命中两个平台，必须放弃推导而不是猜一个。
	require.NotContains(t, platforms, "Mixed")
}

func TestSupplierNewAPIClientFetchNewAPIGroupDescriptions(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken: "access-token",
		TokenType:   "Bearer",
		ExpiresAt:   time.Now().Add(30 * time.Minute),
		UserID:      42,
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.Equal(t, "/api/user/self/groups", r.URL.Path)
		_, _ = w.Write([]byte(`{"success":true,"message":"","data":{
			"Claude-AWSQ":{"desc":"AWSQ","ratio":0.1,"recommended":false},
			"codex-Pro":{"desc":"不降智，高缓存，高稳定","ratio":0.13,"recommended":true},
			"Gemini-反重力":{"desc":"","ratio":0.4,"recommended":false}
		}}`))
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	provider.GroupsURL = "/api/user/self/groups"
	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	descriptions, err := client.FetchNewAPIGroupDescriptions(context.Background(), provider, "secret")
	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"Claude-AWSQ": "AWSQ",
		"codex-Pro":   "不降智，高缓存，高稳定",
	}, descriptions)
}

func TestSupplierNewAPIClientFetchChannelGroupPlatformsKeepsCachedSessionAfterAuthFailure(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	cache.preload(42, SupplierProviderAuthToken{
		AccessToken:  "cached-token",
		RefreshToken: "refresh-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(30 * time.Minute),
		UserID:       42,
	})
	var loginCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/channel/":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"success":false,"message":"forbidden"}`))
		case "/api/user/auth/refresh":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"message":"refresh token expired"}`))
		case "/api/user/login":
			loginCalls++
			t.Fatalf("unexpected login request")
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := supplierNewAPICacheTestProvider(server.URL)
	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	_, err := client.FetchChannelGroupPlatforms(context.Background(), provider, "secret")

	require.Error(t, err)
	require.True(t, IsSupplierProviderReauthRequired(err))
	require.Zero(t, loginCalls)
	cache.mu.Lock()
	defer cache.mu.Unlock()
	require.Zero(t, cache.deleteCalls)
	require.Contains(t, cache.tokens, int64(42))
}
