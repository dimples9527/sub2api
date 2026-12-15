package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// accountCostByGroupRepoStub 只实现账号成本同步用到的仓储方法，
// 其余方法由内嵌接口兜底（本用例不会触发）。
type accountCostByGroupRepoStub struct {
	SupplierProviderDataRepository
	accounts []SupplierProviderAccount
	upserted []SupplierProviderAccountCostRow
}

func (s *accountCostByGroupRepoStub) ListAccounts(_ context.Context, params SupplierProviderDataListParams) (SupplierProviderAccountListResult, error) {
	return SupplierProviderAccountListResult{Items: s.accounts, Total: int64(len(s.accounts))}, nil
}

func (s *accountCostByGroupRepoStub) UpsertAccountCosts(_ context.Context, _ int64, _ time.Time, rows []SupplierProviderAccountCostRow, _ time.Time) error {
	s.upserted = append(s.upserted, rows...)
	return nil
}

// accountCostByGroupRemoteStub 同时实现 key 维度和 group 维度接口，
// 用来断言「按分组取成本」的供应商优先走 group 路径、不会误走 key 路径。
type accountCostByGroupRemoteStub struct {
	SupplierProviderRemoteClient
	byGroupKeys [][]string
	keyCalls    int
	costs       map[string]float64
}

func (c *accountCostByGroupRemoteStub) FetchAccountCosts(_ context.Context, _ *SupplierProvider, _ string, _ []int64) (map[int64]float64, error) {
	c.keyCalls++
	return map[int64]float64{}, nil
}

func (c *accountCostByGroupRemoteStub) FetchAccountCostsByGroup(_ context.Context, _ *SupplierProvider, _ string, _ time.Time, groupKeys []string) (map[string]float64, error) {
	c.byGroupKeys = append(c.byGroupKeys, groupKeys)
	return c.costs, nil
}

// newapi 走 byGroup 路径：按账号 group_key 取花费并落库，且不调用 key 维度接口。
func TestSyncAccountCostUsesGroupPathWhenSupported(t *testing.T) {
	repo := &accountCostByGroupRepoStub{accounts: []SupplierProviderAccount{
		{ID: 101, Name: "CodeX_plus", UpstreamKey: "890", GroupKey: "codex_plus"},
		{ID: 102, Name: "claude", UpstreamKey: "1982", GroupKey: "claude"},
	}}
	remote := &accountCostByGroupRemoteStub{costs: map[string]float64{
		"codex_plus": 1.25,
		"claude":     0.75,
	}}
	svc := &SupplierProviderSyncService{dataRepo: repo, remote: remote}

	result, err := svc.syncAccountCostStage(context.Background(),
		&SupplierProvider{ID: 15, Name: "北鲲", ProviderType: SupplierProviderTypeNewAPI},
		"secret", time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC), "manual", false)

	require.NoError(t, err)
	require.Equal(t, SupplierSyncStatusSuccess, result.Status)
	require.Equal(t, 0, remote.keyCalls, "支持 byGroup 的供应商不应走 key 维度接口")
	require.Len(t, remote.byGroupKeys, 1)
	require.ElementsMatch(t, []string{"codex_plus", "claude"}, remote.byGroupKeys[0])
	require.Len(t, repo.upserted, 2)
	byAccount := make(map[int64]float64)
	for _, row := range repo.upserted {
		require.NotNil(t, row.UpstreamCost)
		byAccount[row.AccountID] = *row.UpstreamCost
	}
	require.InDelta(t, 1.25, byAccount[101], 1e-9)
	require.InDelta(t, 0.75, byAccount[102], 1e-9)
}

// 上游没返回某账号的分组花费时不能写 0（0 会被预警当成「上游没花钱」）。
func TestSyncAccountCostSkipsAccountsWithoutGroupCost(t *testing.T) {
	repo := &accountCostByGroupRepoStub{accounts: []SupplierProviderAccount{
		{ID: 101, Name: "CodeX_plus", UpstreamKey: "890", GroupKey: "codex_plus"},
		{ID: 102, Name: "no-data", UpstreamKey: "999", GroupKey: "no_data"},
	}}
	remote := &accountCostByGroupRemoteStub{costs: map[string]float64{"codex_plus": 2.5}}
	svc := &SupplierProviderSyncService{dataRepo: repo, remote: remote}

	result, err := svc.syncAccountCostStage(context.Background(),
		&SupplierProvider{ID: 15, Name: "北鲲", ProviderType: SupplierProviderTypeNewAPI},
		"secret", time.Now(), "manual", false)

	require.NoError(t, err)
	require.Equal(t, SupplierSyncStatusSuccess, result.Status)
	require.Len(t, repo.upserted, 1)
	require.Equal(t, int64(101), repo.upserted[0].AccountID)
	require.InDelta(t, 2.5, *repo.upserted[0].UpstreamCost, 1e-9)
}

// 注册表必须把 byGroup 能力路由到底层 newapi 客户端，否则同步阶段会退化为 key 路径并
// 以「当前供应商类型未实现账号成本拉取」跳过，账号成本表永远没有 newapi 数据。
func TestSyncAccountCostRoutesNewAPIThroughRemoteRegistry(t *testing.T) {
	cache := newSupplierSub2APIFakeTokenCache()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/user/login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"access_token":"account-cost-token","access_expires_at":4102444800,"user":{"id":42}}}`))
		case "/api/group/":
			_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"CodeX_plus":{"ratio":1},"claude":{"ratio":1}}}`))
		case "/api/log/self/stat":
			switch r.URL.Query().Get("group") {
			case "CodeX_plus":
				_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":50000,"rpm":0,"tpm":0}}`))
			case "claude":
				_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":100000,"rpm":0,"tpm":0}}`))
			default:
				_, _ = w.Write([]byte(`{"success":true,"message":"","data":{"quota":0,"rpm":0,"tpm":0}}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	repo := &accountCostByGroupRepoStub{accounts: []SupplierProviderAccount{
		{ID: 101, Name: "CodeX_plus", UpstreamKey: "890", GroupKey: "codex_plus"},
		{ID: 102, Name: "claude", UpstreamKey: "1982", GroupKey: "claude"},
	}}
	registry := NewSupplierProviderRemoteRegistry(server.Client(), cache, nil)
	svc := &SupplierProviderSyncService{dataRepo: repo, remote: registry}
	provider := supplierNewAPICacheTestProvider(server.URL)
	provider.ID = 15
	provider.Name = "北鲲"

	result, err := svc.syncAccountCostStage(context.Background(), provider, "secret",
		time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC), "manual", false)

	require.NoError(t, err)
	require.Equal(t, SupplierSyncStatusSuccess, result.Status, "message=%s", result.Message)
	require.Len(t, repo.upserted, 2)
	byAccount := make(map[int64]float64)
	for _, row := range repo.upserted {
		require.NotNil(t, row.UpstreamCost)
		byAccount[row.AccountID] = *row.UpstreamCost
	}
	require.InDelta(t, 50000.0/500000.0, byAccount[101], 1e-9)
	require.InDelta(t, 100000.0/500000.0, byAccount[102], 1e-9)
}

// 注册表统一实现了两条成本路径的方法，但只有 newapi 底层客户端支持 byGroup；
// 能力查询必须按供应商区分，否则 sub2api 会被误判走分组路径。
func TestSupplierProviderRemoteRegistryAccountCostByGroupCapability(t *testing.T) {
	registry := NewSupplierProviderRemoteRegistry(http.DefaultClient, newSupplierSub2APIFakeTokenCache(), nil)
	require.True(t, registry.SupportsAccountCostByGroup(&SupplierProvider{ProviderType: SupplierProviderTypeNewAPI}))
	require.False(t, registry.SupportsAccountCostByGroup(&SupplierProvider{ProviderType: SupplierProviderTypeSub2API}))
	_, err := registry.FetchAccountCostsByGroup(context.Background(),
		&SupplierProvider{ProviderType: SupplierProviderTypeSub2API}, "secret", time.Now(), []string{"g"})
	require.ErrorIs(t, err, ErrSupplierProviderAccountCostUnsupported)
}
