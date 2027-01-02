package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type maintenanceDataStub struct {
	SupplierProviderDataRepository
	row                   SupplierProviderAccount
	notFound              bool
	mapping               *SupplierProviderGroup
	commonPlatform        string
	updatedRemark         string
	remarkUpdated         bool
	boundLocalID          *int64
	bindableAccounts      []SupplierBindableLocalAccount
	setGroupPlatformKey   string
	setGroupPlatformValue string
}

func (s *maintenanceDataStub) GetSupplierProviderAccount(_ context.Context, _ int64) (SupplierProviderAccount, error) {
	if s.notFound {
		return SupplierProviderAccount{}, ErrSupplierProviderAccountNotFound
	}
	return s.row, nil
}

func (s *maintenanceDataStub) GetGroupMappingByUpstreamKey(_ context.Context, _ int64, _ string) (*SupplierProviderGroup, error) {
	return s.mapping, nil
}

func (s *maintenanceDataStub) GetProviderCommonEffectivePlatform(_ context.Context, _ int64) (string, error) {
	return s.commonPlatform, nil
}

func (s *maintenanceDataStub) UpdateAccountRemark(_ context.Context, _ int64, remark string) error {
	s.updatedRemark = remark
	s.remarkUpdated = true
	return nil
}

func (s *maintenanceDataStub) SetAccountLocalMapping(_ context.Context, _ int64, localAccountID *int64) error {
	s.boundLocalID = localAccountID
	return nil
}

func (s *maintenanceDataStub) ListBindableLocalAccounts(_ context.Context, _ SupplierBindableLocalAccountListParams) (SupplierBindableLocalAccountListResult, error) {
	return SupplierBindableLocalAccountListResult{Items: s.bindableAccounts}, nil
}

func (s *maintenanceDataStub) SetUpstreamGroupPlatform(_ context.Context, _ int64, upstreamGroupKey, platform string) error {
	s.setGroupPlatformKey = upstreamGroupKey
	s.setGroupPlatformValue = platform
	return nil
}

type maintenanceProviderStub struct {
	SupplierProviderRepository
	provider *SupplierProvider
}

func (s *maintenanceProviderStub) GetByID(_ context.Context, _ int64) (*SupplierProvider, error) {
	return s.provider, nil
}

type maintenanceRemoteStub struct {
	SupplierProviderRemoteClient
	secrets map[string]string
	err     error
}

func (s *maintenanceRemoteStub) FetchAccountSecrets(_ context.Context, _ *SupplierProvider, _ string) (map[string]string, error) {
	return s.secrets, s.err
}

type maintenanceAdminStub struct {
	account        *Account
	getErr         error
	createInput    *CreateAccountInput
	updateInput    *UpdateAccountInput
	updatedID      int64
	createdAccount *Account
}

func (s *maintenanceAdminStub) GetAccount(_ context.Context, _ int64) (*Account, error) {
	return s.account, s.getErr
}

func (s *maintenanceAdminStub) CreateAccount(_ context.Context, input *CreateAccountInput) (*Account, error) {
	s.createInput = input
	return s.createdAccount, nil
}

func (s *maintenanceAdminStub) UpdateAccount(_ context.Context, id int64, input *UpdateAccountInput) (*Account, error) {
	s.updatedID = id
	s.updateInput = input
	return s.account, nil
}

type maintenancePreviewStub struct {
	group *BillingGroupInfo
	err   error
}

func (s *maintenancePreviewStub) PreviewGroup(_ context.Context, _ *Account) (*BillingGroupInfo, error) {
	return s.group, s.err
}

type maintenanceNewAPIDescStub struct {
	SupplierProviderRemoteClient
	descriptions map[string]string
	err          error
}

func (s *maintenanceNewAPIDescStub) FetchNewAPIGroupDescriptions(_ context.Context, _ *SupplierProvider, _ string) (map[string]string, error) {
	return s.descriptions, s.err
}

func TestSupplierAccountMaintenanceSyncAccountRemarkOnlyTouchesNotes(t *testing.T) {
	localID := int64(88)
	data := &maintenanceDataStub{row: SupplierProviderAccount{
		ID:             10,
		ProviderID:     2,
		UpstreamKey:    "key-10",
		Name:           "upstream-name",
		LocalAccountID: &localID,
		Remark:         "",
	}}
	admin := &maintenanceAdminStub{account: &Account{ID: localID, Name: "local-name", Platform: PlatformAnthropic}}
	preview := &maintenancePreviewStub{group: &BillingGroupInfo{Name: "VIP", Description: "  VIP 专线  "}}
	svc := NewSupplierAccountMaintenanceService(&maintenanceProviderStub{}, data, &maintenanceRemoteStub{}, nil, admin, preview)

	res, err := svc.SyncAccountRemark(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, "synced", res.Status)
	require.Equal(t, "VIP 专线", res.Remark)
	require.Equal(t, localID, res.LocalAccountID)
	require.NotNil(t, admin.updateInput)
	require.Equal(t, "VIP 专线", *admin.updateInput.Notes)
	require.Empty(t, admin.updateInput.Name)
	require.Nil(t, admin.updateInput.GroupIDs)
	require.Nil(t, admin.updateInput.Credentials)
	require.True(t, data.remarkUpdated)
	require.Equal(t, "VIP 专线", data.updatedRemark)
}

func TestSupplierAccountMaintenanceSyncAccountRemarkSkipsEmptyDescription(t *testing.T) {
	localID := int64(88)
	data := &maintenanceDataStub{row: SupplierProviderAccount{ID: 10, LocalAccountID: &localID, Remark: "人工备注"}}
	admin := &maintenanceAdminStub{account: &Account{ID: localID}}
	svc := NewSupplierAccountMaintenanceService(&maintenanceProviderStub{}, data, &maintenanceRemoteStub{}, nil, admin, &maintenancePreviewStub{group: &BillingGroupInfo{}})

	res, err := svc.SyncAccountRemark(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, "skipped", res.Status)
	require.Nil(t, admin.updateInput)
	require.False(t, data.remarkUpdated)
}

func TestSupplierAccountMaintenanceSyncAccountRemarkRequiresMatch(t *testing.T) {
	data := &maintenanceDataStub{row: SupplierProviderAccount{ID: 10}}
	svc := NewSupplierAccountMaintenanceService(&maintenanceProviderStub{}, data, &maintenanceRemoteStub{}, nil, &maintenanceAdminStub{}, &maintenancePreviewStub{})

	_, err := svc.SyncAccountRemark(context.Background(), 10)
	require.Error(t, err)
	require.Contains(t, err.Error(), "尚未匹配")
}

func TestSupplierAccountMaintenanceCreateLocalAccountWithDefaults(t *testing.T) {
	groupID := int64(7)
	data := &maintenanceDataStub{
		row: SupplierProviderAccount{
			ID:                10,
			ProviderID:        2,
			UpstreamKey:       "123",
			Name:              "上游账号A",
			GroupKey:          "group-1",
			EffectivePlatform: PlatformAnthropic,
			Remark:            "行备注",
		},
		mapping: &SupplierProviderGroup{LocalGroupID: &groupID, EffectivePlatform: PlatformAnthropic},
	}
	provider := &maintenanceProviderStub{provider: &SupplierProvider{ID: 2, BaseURL: "https://upstream.example.com"}}
	remote := &maintenanceRemoteStub{secrets: map[string]string{"123": "sk-real-secret"}}
	admin := &maintenanceAdminStub{createdAccount: &Account{ID: 99, Name: "上游账号A"}}
	svc := NewSupplierAccountMaintenanceService(provider, data, remote, nil, admin, &maintenancePreviewStub{})

	res, err := svc.CreateLocalAccount(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, int64(99), res.LocalAccountID)
	require.Equal(t, PlatformAnthropic, res.Platform)
	require.True(t, res.GroupBound)
	require.NotNil(t, admin.createInput)
	require.Equal(t, "上游账号A", admin.createInput.Name)
	require.Equal(t, "行备注", *admin.createInput.Notes)
	require.Equal(t, PlatformAnthropic, admin.createInput.Platform)
	require.Equal(t, AccountTypeAPIKey, admin.createInput.Type)
	require.Equal(t, map[string]any{
		"api_key":   "sk-real-secret",
		"base_url":  "https://upstream.example.com",
		"pool_mode": true,
	}, admin.createInput.Credentials)
	require.Equal(t, 500, admin.createInput.Concurrency)
	require.Equal(t, 10, admin.createInput.Priority)
	require.True(t, admin.createInput.SkipDefaultGroupBind)
	require.Equal(t, []int64{groupID}, admin.createInput.GroupIDs)
	require.Nil(t, admin.createInput.ProxyID)
	require.Nil(t, admin.createInput.ExpiresAt)
	require.Nil(t, admin.createInput.RateMultiplier)
	require.Nil(t, admin.createInput.LoadFactor)
	require.Empty(t, admin.createInput.Extra)
	require.NotNil(t, data.boundLocalID)
	require.Equal(t, int64(99), *data.boundLocalID)
	require.NotContains(t, res.Message, "sk-real-secret")
}

func TestSupplierAccountMaintenanceCreateLocalAccountRejectsMissingSecret(t *testing.T) {
	data := &maintenanceDataStub{row: SupplierProviderAccount{
		ID: 10, ProviderID: 2, UpstreamKey: "123", Name: "A", EffectivePlatform: PlatformAnthropic,
	}}
	svc := NewSupplierAccountMaintenanceService(
		&maintenanceProviderStub{provider: &SupplierProvider{ID: 2, BaseURL: "https://upstream.example.com"}},
		data,
		&maintenanceRemoteStub{secrets: map[string]string{"other": "sk-other"}},
		nil,
		&maintenanceAdminStub{},
		&maintenancePreviewStub{},
	)
	_, err := svc.CreateLocalAccount(context.Background(), 10)
	require.Error(t, err)
	require.Contains(t, err.Error(), "API Key 明文")
}

func TestSupplierAccountMaintenanceCreateLocalAccountRejectsDuplicateName(t *testing.T) {
	data := &maintenanceDataStub{
		row: SupplierProviderAccount{
			ID: 10, ProviderID: 2, UpstreamKey: "123", Name: "同名账号", EffectivePlatform: PlatformAnthropic,
		},
		bindableAccounts: []SupplierBindableLocalAccount{{ID: 55, Name: "同名账号", Platform: PlatformAnthropic}},
	}
	admin := &maintenanceAdminStub{}
	svc := NewSupplierAccountMaintenanceService(
		&maintenanceProviderStub{provider: &SupplierProvider{ID: 2, BaseURL: "https://upstream.example.com"}},
		data,
		&maintenanceRemoteStub{secrets: map[string]string{"123": "sk-real"}},
		nil,
		admin,
		&maintenancePreviewStub{},
	)
	_, err := svc.CreateLocalAccount(context.Background(), 10)
	require.Error(t, err)
	require.Contains(t, err.Error(), "同名本地账号")
	require.Nil(t, admin.createInput)
}

func TestSupplierAccountMaintenanceCreateLocalAccountFallsBackToCommonPlatform(t *testing.T) {
	data := &maintenanceDataStub{
		row:            SupplierProviderAccount{ID: 10, ProviderID: 2, UpstreamKey: "123", Name: "A"},
		commonPlatform: PlatformOpenAI,
	}
	admin := &maintenanceAdminStub{createdAccount: &Account{ID: 99, Name: "A"}}
	svc := NewSupplierAccountMaintenanceService(
		&maintenanceProviderStub{provider: &SupplierProvider{ID: 2, BaseURL: "https://upstream.example.com"}},
		data,
		&maintenanceRemoteStub{secrets: map[string]string{"123": "sk-real"}},
		nil,
		admin,
		&maintenancePreviewStub{},
	)
	res, err := svc.CreateLocalAccount(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, PlatformOpenAI, res.Platform)
	require.False(t, res.GroupBound)
	require.True(t, admin.createInput.SkipDefaultGroupBind)
	require.Empty(t, admin.createInput.GroupIDs)
}

func TestSupplierAccountMaintenanceSecretPairNeverTreatsKeyIDAsSecret(t *testing.T) {
	key, secret := supplierSub2APIAccountSecretPair(map[string]any{
		"id":      float64(123),
		"name":    "Primary Account",
		"api_key": "sk-real-secret",
	})
	require.Equal(t, "123", key)
	require.Equal(t, "sk-real-secret", secret)

	// sub2api 2.0 的 /api/v1/keys 把完整 API Key 放在 key 字段。
	key, secret = supplierSub2APIAccountSecretPair(map[string]any{
		"id":   float64(123),
		"name": "Primary Account",
		"key":  "sk-0123456789abcdef0123456789abcdef",
	})
	require.Equal(t, "123", key)
	require.Equal(t, "sk-0123456789abcdef0123456789abcdef", secret)

	key, secret = supplierSub2APIAccountSecretPair(map[string]any{
		"id":   float64(123),
		"name": "Primary Account",
	})
	require.Equal(t, "123", key)
	require.Empty(t, secret)

	// 短标识或脱敏占位不当作密钥明文。
	for _, candidate := range []string{"key-1", "sk-****abcd", "sk-abcd…wxyz", "sk-0123456789abcdef"} {
		key, secret = supplierSub2APIAccountSecretPair(map[string]any{
			"id":   float64(123),
			"name": "Primary Account",
			"key":  candidate,
		})
		require.Equal(t, "123", key, "candidate=%s", candidate)
		if candidate == "sk-0123456789abcdef" {
			require.Equal(t, candidate, secret)
			continue
		}
		require.Empty(t, secret, "candidate=%s", candidate)
	}
}

func TestSupplierAccountMaintenanceCreateLocalAccountWithPreferredPlatform(t *testing.T) {
	data := &maintenanceDataStub{
		row: SupplierProviderAccount{
			ID: 10, ProviderID: 2, UpstreamKey: "123", Name: "上游账号A", GroupKey: "Claude-AWSQ",
		},
	}
	provider := &maintenanceProviderStub{provider: &SupplierProvider{ID: 2, BaseURL: "https://upstream.example.com"}}
	remote := &maintenanceRemoteStub{secrets: map[string]string{"123": "sk-real-secret"}}
	admin := &maintenanceAdminStub{createdAccount: &Account{ID: 99, Name: "上游账号A"}}
	svc := NewSupplierAccountMaintenanceService(provider, data, remote, nil, admin, &maintenancePreviewStub{})

	_, err := svc.CreateLocalAccount(context.Background(), 10)
	require.Error(t, err)
	require.Contains(t, err.Error(), "无法推导业务平台")

	res, err := svc.CreateLocalAccount(context.Background(), 10, "anthropic")
	require.NoError(t, err)
	require.Equal(t, PlatformAnthropic, res.Platform)
	require.Equal(t, PlatformAnthropic, admin.createInput.Platform)
	require.Equal(t, "Claude-AWSQ", data.setGroupPlatformKey)
	require.Equal(t, PlatformAnthropic, data.setGroupPlatformValue)
}

func TestSupplierAccountMaintenanceCreateLocalAccountUsesInferredGroupPlatform(t *testing.T) {
	data := &maintenanceDataStub{
		row: SupplierProviderAccount{
			ID: 10, ProviderID: 2, UpstreamKey: "123", Name: "codex-Pro", GroupKey: "codex-Pro",
		},
		mapping: &SupplierProviderGroup{EffectivePlatform: PlatformOpenAI, UpstreamPlatform: PlatformOpenAI},
	}
	provider := &maintenanceProviderStub{provider: &SupplierProvider{ID: 2, BaseURL: "https://upstream.example.com"}}
	remote := &maintenanceRemoteStub{secrets: map[string]string{"123": "sk-real-secret"}}
	admin := &maintenanceAdminStub{createdAccount: &Account{ID: 99, Name: "codex-Pro"}}
	svc := NewSupplierAccountMaintenanceService(provider, data, remote, nil, admin, &maintenancePreviewStub{})

	res, err := svc.CreateLocalAccount(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, PlatformOpenAI, res.Platform)
	require.Equal(t, PlatformOpenAI, admin.createInput.Platform)
	require.Empty(t, data.setGroupPlatformKey)
}

func TestSupplierAccountMaintenanceSyncAccountRemarkUsesNewAPIGroupDesc(t *testing.T) {
	localID := int64(88)
	data := &maintenanceDataStub{row: SupplierProviderAccount{
		ID: 10, ProviderID: 2, GroupKey: "codex-Pro", GroupName: "codex-Pro", LocalAccountID: &localID,
	}}
	provider := &maintenanceProviderStub{provider: &SupplierProvider{ID: 2, ProviderType: SupplierProviderTypeNewAPI}}
	remote := &maintenanceNewAPIDescStub{descriptions: map[string]string{"codex-Pro": "不降智，高缓存，高稳定"}}
	admin := &maintenanceAdminStub{account: &Account{ID: localID, Name: "local-name", Platform: PlatformOpenAI}}
	svc := NewSupplierAccountMaintenanceService(provider, data, remote, nil, admin, &maintenancePreviewStub{})

	res, err := svc.SyncAccountRemark(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, "synced", res.Status)
	require.Equal(t, "不降智，高缓存，高稳定", res.Remark)
	require.NotNil(t, admin.updateInput.Notes)
	require.Equal(t, "不降智，高缓存，高稳定", *admin.updateInput.Notes)
	require.Equal(t, "不降智，高缓存，高稳定", data.updatedRemark)
}

type maintenanceBatchDataStub struct {
	SupplierProviderDataRepository
	rows    map[int64]SupplierProviderAccount
	updated map[int64]string
}

func (s *maintenanceBatchDataStub) GetSupplierProviderAccount(_ context.Context, id int64) (SupplierProviderAccount, error) {
	row, ok := s.rows[id]
	if !ok {
		return SupplierProviderAccount{}, ErrSupplierProviderAccountNotFound
	}
	return row, nil
}

func (s *maintenanceBatchDataStub) UpdateAccountRemark(_ context.Context, id int64, remark string) error {
	if s.updated == nil {
		s.updated = make(map[int64]string)
	}
	s.updated[id] = remark
	return nil
}

type maintenanceAdminByIDStub struct {
	maintenanceAdminStub
}

func (s *maintenanceAdminByIDStub) GetAccount(_ context.Context, id int64) (*Account, error) {
	return &Account{ID: id, Name: "local"}, nil
}

func (s *maintenanceAdminByIDStub) UpdateAccount(_ context.Context, id int64, input *UpdateAccountInput) (*Account, error) {
	s.updatedID = id
	s.updateInput = input
	return &Account{ID: id}, nil
}

type maintenanceBatchPreviewStub struct {
	descriptions map[int64]string
	errByID      map[int64]error
}

func (s *maintenanceBatchPreviewStub) PreviewGroup(_ context.Context, account *Account) (*BillingGroupInfo, error) {
	if err := s.errByID[account.ID]; err != nil {
		return nil, err
	}
	return &BillingGroupInfo{Description: s.descriptions[account.ID]}, nil
}

func TestSupplierAccountMaintenanceBatchSyncAccountRemark(t *testing.T) {
	local10, local12, local13 := int64(88), int64(90), int64(92)
	data := &maintenanceBatchDataStub{rows: map[int64]SupplierProviderAccount{
		10: {ID: 10, ProviderID: 2, LocalAccountID: &local10},
		11: {ID: 11, ProviderID: 2}, // 未匹配本地账号
		12: {ID: 12, ProviderID: 2, LocalAccountID: &local12},
		13: {ID: 13, ProviderID: 2, LocalAccountID: &local13}, // 上游读取失败
	}}
	admin := &maintenanceAdminByIDStub{}
	preview := &maintenanceBatchPreviewStub{
		descriptions: map[int64]string{88: "VIP 专线"},
		errByID:      map[int64]error{92: errors.New("upstream unavailable")},
	}
	svc := NewSupplierAccountMaintenanceService(&maintenanceProviderStub{}, data, &maintenanceRemoteStub{}, nil, admin, preview)

	res, err := svc.BatchSyncAccountRemark(context.Background(), []int64{10, 10, 11, 12, 13})
	require.NoError(t, err)
	require.Equal(t, 4, res.Total) // 去重后 4 条
	require.Equal(t, 1, res.Synced)
	require.Equal(t, 2, res.Skipped) // 未匹配 + 上游描述为空
	require.Equal(t, 1, res.Failed)  // 单条失败不中断整批
	require.Len(t, res.Items, 4)
	require.Equal(t, "VIP 专线", data.updated[10])
	require.Equal(t, "VIP 专线", *admin.updateInput.Notes)
	require.Equal(t, "skipped", res.Items[1].Status)
	require.Equal(t, "skipped", res.Items[2].Status)
	require.Equal(t, "failed", res.Items[3].Status)
	require.Contains(t, res.Items[3].Message, "读取上游分组描述失败")

	_, err = svc.BatchSyncAccountRemark(context.Background(), nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "请先勾选")

	tooMany := make([]int64, 201)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	_, err = svc.BatchSyncAccountRemark(context.Background(), tooMany)
	require.Error(t, err)
	require.Contains(t, err.Error(), "200")
}
