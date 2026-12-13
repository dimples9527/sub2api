package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// newAPI group cost 走 /api/log/self/stat：new-api 没有一次返回全部分组花费的接口，
// 只能先取分组列表，再逐组按 quota 查询。这里覆盖三条关键行为：
// 逐组请求并换算金额、空分组不算 0、任一组失败整体失败。
func TestSupplierNewAPIClientFetchGroupCostsPerGroup(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	requestedGroups := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"group-cost-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/group/":
			_, _ = w.Write([]byte(`{"success":true,"message":"","data":{
				"default":{"ratio":1},
				"CodeX_plus":{"ratio":1.5}
			}}`))
		case "/api/log/self/stat":
			group := r.URL.Query().Get("group")
			requestedGroups = append(requestedGroups, group)
			// 当日边界必须是上海时区的 00:00:00 ~ 23:59:59。
			loc := time.FixedZone("Asia/Shanghai", 8*60*60)
			start := time.Date(2026, 8, 18, 0, 0, 0, 0, loc)
			require.Equal(t, strconv.FormatInt(start.Unix(), 10), r.URL.Query().Get("start_timestamp"))
			require.Equal(t, strconv.FormatInt(start.AddDate(0, 0, 1).Add(-time.Second).Unix(), 10), r.URL.Query().Get("end_timestamp"))
			switch group {
			case "CodeX_plus":
				// 与你给的实测样例一致：quota 20249 → $0.040498
				_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":20249,"rpm":0,"tpm":0}}`))
			case "default":
				_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":500000,"rpm":0,"tpm":0}}`))
			default:
				_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":0,"rpm":0,"tpm":0}}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	items, err := client.FetchGroupCosts(context.Background(),
		supplierNewAPICacheTestProvider(server.URL), "secret",
		time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	// 只按分组名查询，空分组（group= 全部）不能当成一个分组拉取。
	require.ElementsMatch(t, []string{"default", "CodeX_plus"}, requestedGroups)

	costs := make(map[string]float64, len(items))
	for _, item := range items {
		costs[item.GroupName] = item.ActualCost
	}
	require.InDelta(t, 20249.0/500000.0, costs["CodeX_plus"], 1e-9)
	require.InDelta(t, 1.0, costs["default"], 1e-9)
}

func TestSupplierNewAPIClientFetchGroupCostsEmptyGroups(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"empty-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/group/":
			_, _ = w.Write([]byte(`{"success":true,"message":"","data":{}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	_, err := client.FetchGroupCosts(context.Background(),
		supplierNewAPICacheTestProvider(server.URL), "secret", time.Now())
	// 空分组必须可识别：调用方据此保留历史值，而不是写 0。
	require.Error(t, err)
	require.True(t, IsSupplierProviderGroupCostEmpty(err), "got %v", err)
}

func TestSupplierNewAPIClientFetchGroupCostsFailsWholeCallOnGroupError(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"partial-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/group/":
			_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"good":{"ratio":1},"broken":{"ratio":1}}}`))
		case "/api/log/self/stat":
			if r.URL.Query().Get("group") == "broken" {
				_, _ = w.Write([]byte(`{"success":false,"message":"boom"}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":1000}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewSupplierNewAPIClient(server.Client(), cache, nil)
	_, err := client.FetchGroupCosts(context.Background(),
		supplierNewAPICacheTestProvider(server.URL), "secret", time.Now())
	// 单组失败不能让其余分组按 0 计入合计。
	require.Error(t, err)
	require.Contains(t, err.Error(), "broken")
}
