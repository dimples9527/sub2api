package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// SupplierLocalAccountAdminPort 仅暴露供应商账号维护动作所需的本地账号管理能力，
// 由 AdminService 实现，避免在业务模块中依赖完整的 AdminService 接口。
type SupplierLocalAccountAdminPort interface {
	GetAccount(ctx context.Context, id int64) (*Account, error)
	CreateAccount(ctx context.Context, input *CreateAccountInput) (*Account, error)
	UpdateAccount(ctx context.Context, id int64, input *UpdateAccountInput) (*Account, error)
}

// SupplierUpstreamGroupPreviewer 仅暴露上游分组描述预览能力。
type SupplierUpstreamGroupPreviewer interface {
	PreviewGroup(ctx context.Context, account *Account) (*BillingGroupInfo, error)
}

// SupplierNewAPIGroupDescriptionFetcher 仅暴露 New API 分组描述读取能力。
type SupplierNewAPIGroupDescriptionFetcher interface {
	FetchNewAPIGroupDescriptions(ctx context.Context, provider *SupplierProvider, password string) (map[string]string, error)
}

// SupplierAccountRemarkSyncResult 是「同步备注」的结果。
type SupplierAccountRemarkSyncResult struct {
	AccountID      int64  `json:"account_id"`
	LocalAccountID int64  `json:"local_account_id,omitempty"`
	Remark         string `json:"remark,omitempty"`
	Status         string `json:"status"`
	Message        string `json:"message"`
}

// SupplierAccountRemarkBatchSyncResult 是「批量同步备注」的汇总与逐条明细。
type SupplierAccountRemarkBatchSyncResult struct {
	Total   int                               `json:"total"`
	Synced  int                               `json:"synced"`
	Skipped int                               `json:"skipped"`
	Failed  int                               `json:"failed"`
	Items   []SupplierAccountRemarkSyncResult `json:"items"`
}

// SupplierLocalAccountCreateResult 是「一键创建本地账号」的结果，不包含任何密钥信息。
type SupplierLocalAccountCreateResult struct {
	AccountID        int64  `json:"account_id"`
	LocalAccountID   int64  `json:"local_account_id"`
	LocalAccountName string `json:"local_account_name"`
	Platform         string `json:"platform"`
	GroupBound       bool   `json:"group_bound"`
	Message          string `json:"message"`
}

// SupplierAccountMaintenanceService 承载供应商账号管理页的两个行级动作：
//  1. 同步备注：只把上游 group_description 写入已匹配本地账号的 notes，不碰名称、分组与倍率；
//  2. 一键创建本地账号：按上游账号实时读取 API Key 明文，创建可用的本地 apikey 账号并回写绑定。
//
// 与常规账号同步严格隔离：常规同步仍不保存密钥，密钥不落中间表、不写日志、不进响应。
type SupplierAccountMaintenanceService struct {
	providerRepo         SupplierProviderRepository
	dataRepo             SupplierProviderDataRepository
	remote               SupplierProviderRemoteClient
	encryptor            SecretEncryptor
	localAccountAdmin    SupplierLocalAccountAdminPort
	upstreamBillingProbe SupplierUpstreamGroupPreviewer
}

func NewSupplierAccountMaintenanceService(
	providerRepo SupplierProviderRepository,
	dataRepo SupplierProviderDataRepository,
	remote SupplierProviderRemoteClient,
	encryptor SecretEncryptor,
	localAccountAdmin SupplierLocalAccountAdminPort,
	upstreamBillingProbe SupplierUpstreamGroupPreviewer,
) *SupplierAccountMaintenanceService {
	return &SupplierAccountMaintenanceService{
		providerRepo:         providerRepo,
		dataRepo:             dataRepo,
		remote:               remote,
		encryptor:            encryptor,
		localAccountAdmin:    localAccountAdmin,
		upstreamBillingProbe: upstreamBillingProbe,
	}
}

func (s *SupplierAccountMaintenanceService) providerPassword(provider *SupplierProvider) string {
	stored := strings.TrimSpace(provider.PasswordEncrypted)
	if stored == "" || s.encryptor == nil {
		return stored
	}
	password, err := s.encryptor.Decrypt(stored)
	if err != nil {
		return stored
	}
	return password
}

// SyncAccountRemark 把上游分组描述同步到已匹配本地账号的备注。
// 上游描述为空时跳过，避免上游异常清空人工维护的备注。
func (s *SupplierAccountMaintenanceService) SyncAccountRemark(ctx context.Context, accountID int64) (SupplierAccountRemarkSyncResult, error) {
	result := SupplierAccountRemarkSyncResult{AccountID: accountID, Status: "skipped"}
	if accountID <= 0 || s.dataRepo == nil || s.localAccountAdmin == nil {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_REMARK_SYNC_UNAVAILABLE", "备注同步服务不可用")
	}

	row, err := s.dataRepo.GetSupplierProviderAccount(ctx, accountID)
	if err != nil {
		return result, err
	}
	if row.LocalAccountID == nil || *row.LocalAccountID <= 0 {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_UNMATCHED", "该上游账号尚未匹配本地账号，无法同步备注")
	}
	localAccountID := *row.LocalAccountID
	result.LocalAccountID = localAccountID

	description := ""
	// New API 站点没有 /v1/sub2api/billing?include=group，分组描述在 /api/user/self/groups 的 desc 中。
	var provider *SupplierProvider
	if s.providerRepo != nil {
		provider, err = s.providerRepo.GetByID(ctx, row.ProviderID)
		if err != nil {
			return result, err
		}
	}
	isNewAPI := provider != nil && normalizeSupplierProviderType(provider.ProviderType) == SupplierProviderTypeNewAPI
	if isNewAPI {
		if fetcher, ok := s.remote.(SupplierNewAPIGroupDescriptionFetcher); ok {
			description, err = s.newAPIGroupDescription(ctx, row, provider, fetcher)
			if err != nil {
				return result, infraerrors.New(http.StatusBadGateway, "SUPPLIER_UPSTREAM_GROUP_PREVIEW_FAILED", "读取上游分组描述失败，请稍后重试")
			}
		}
	} else {
		if s.upstreamBillingProbe == nil {
			return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_REMARK_SYNC_UNAVAILABLE", "备注同步服务不可用")
		}
		account, accountErr := s.localAccountAdmin.GetAccount(ctx, localAccountID)
		if accountErr != nil {
			return result, accountErr
		}
		group, previewErr := s.upstreamBillingProbe.PreviewGroup(ctx, account)
		if previewErr != nil {
			return result, infraerrors.New(http.StatusBadGateway, "SUPPLIER_UPSTREAM_GROUP_PREVIEW_FAILED", "读取上游分组描述失败，请稍后重试")
		}
		if group != nil {
			description = strings.TrimSpace(group.Description)
		}
	}
	if description == "" {
		result.Message = "上游分组描述为空，未覆盖本地备注"
		return result, nil
	}

	notes := description
	if _, err := s.localAccountAdmin.UpdateAccount(ctx, localAccountID, &UpdateAccountInput{Notes: &notes}); err != nil {
		return result, err
	}
	// 仅在上游行备注为空时顺带回填，保留人工维护的行级备注。
	if strings.TrimSpace(row.Remark) == "" {
		_ = s.dataRepo.UpdateAccountRemark(ctx, row.ID, description)
	}
	result.Remark = description
	result.Status = "synced"
	result.Message = "备注已同步到本地账号"
	return result, nil
}

// BatchSyncAccountRemark 逐条复用 SyncAccountRemark 同步备注，汇总成功/跳过/失败并保留明细。
// 单条未匹配或上游描述为空视为跳过，不中断整批；单条失败也只记入该条明细。
func (s *SupplierAccountMaintenanceService) BatchSyncAccountRemark(ctx context.Context, accountIDs []int64) (SupplierAccountRemarkBatchSyncResult, error) {
	result := SupplierAccountRemarkBatchSyncResult{
		Items: make([]SupplierAccountRemarkSyncResult, 0, len(accountIDs)),
	}
	if len(accountIDs) == 0 {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_REMARK_SYNC_EMPTY", "请先勾选要同步备注的账号")
	}
	const maxBatchSize = 200
	if len(accountIDs) > maxBatchSize {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_REMARK_SYNC_TOO_MANY", "单次最多同步 200 个账号的备注")
	}

	seen := make(map[int64]struct{}, len(accountIDs))
	for _, id := range accountIDs {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result.Total++

		item, err := s.SyncAccountRemark(ctx, id)
		if err != nil {
			message := infraerrors.Message(err)
			if message == "" {
				message = err.Error()
			}
			item.Status = "failed"
			item.Message = message
			if infraerrors.Reason(err) == "SUPPLIER_ACCOUNT_UNMATCHED" {
				item.Status = "skipped"
				result.Skipped++
			} else {
				result.Failed++
			}
			result.Items = append(result.Items, item)
			continue
		}
		if item.Status == "synced" {
			result.Synced++
		} else {
			result.Skipped++
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

// newAPIGroupDescription 按行上游分组名/分组键匹配 New API 的 desc。
func (s *SupplierAccountMaintenanceService) newAPIGroupDescription(
	ctx context.Context,
	row SupplierProviderAccount,
	provider *SupplierProvider,
	fetcher SupplierNewAPIGroupDescriptionFetcher,
) (string, error) {
	descriptions, err := fetcher.FetchNewAPIGroupDescriptions(ctx, provider, s.providerPassword(provider))
	if err != nil {
		return "", err
	}
	groupName := strings.TrimSpace(row.GroupName)
	groupKey := strings.TrimSpace(row.GroupKey)
	for _, candidate := range []string{
		groupName,
		groupKey,
		normalizeSupplierNewAPIGroupName(groupName),
		normalizeSupplierNewAPIGroupName(groupKey),
	} {
		if candidate == "" {
			continue
		}
		if description := strings.TrimSpace(descriptions[candidate]); description != "" {
			return description, nil
		}
	}
	return "", nil
}

// CreateLocalAccount 为未匹配的上游账号一键创建对应的本地 API Key 账号并回写绑定。
// preferredPlatform 可选：当上游与本地均无法推导平台时，由前端弹框让用户选定并传入，
// 创建成功后把平台记到上游分组上，下次同分组账号即可自动推导。
func (s *SupplierAccountMaintenanceService) CreateLocalAccount(ctx context.Context, accountID int64, preferredPlatform ...string) (SupplierLocalAccountCreateResult, error) {
	result := SupplierLocalAccountCreateResult{AccountID: accountID}
	if accountID <= 0 || s.dataRepo == nil || s.providerRepo == nil || s.localAccountAdmin == nil {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_CREATE_UNAVAILABLE", "一键创建服务不可用")
	}

	row, err := s.dataRepo.GetSupplierProviderAccount(ctx, accountID)
	if err != nil {
		return result, err
	}
	if row.LocalAccountID != nil && *row.LocalAccountID > 0 {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_ALREADY_MATCHED", "该上游账号已匹配本地账号，无需重复创建")
	}

	secretClient, ok := s.remote.(SupplierProviderRemoteAccountSecretClient)
	if !ok {
		return result, ErrSupplierProviderAccountSecretsUnsupported
	}
	provider, err := s.providerRepo.GetByID(ctx, row.ProviderID)
	if err != nil {
		return result, err
	}
	baseURL := strings.TrimSpace(provider.BaseURL)
	if baseURL == "" {
		return result, infraerrors.BadRequest("SUPPLIER_BASE_URL_MISSING", "该供应商未配置 Base URL，无法创建本地账号")
	}
	secrets, err := secretClient.FetchAccountSecrets(ctx, provider, s.providerPassword(provider))
	if err != nil {
		return result, err
	}
	apiKey := strings.TrimSpace(secrets[strings.TrimSpace(row.UpstreamKey)])
	if apiKey == "" {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_SECRET_MISSING", "上游未返回该账号的 API Key 明文，无法自动创建，请手动创建本地账号后再绑定")
	}

	var mapping *SupplierProviderGroup
	if strings.TrimSpace(row.GroupKey) != "" {
		mapping, err = s.dataRepo.GetGroupMappingByUpstreamKey(ctx, row.ProviderID, strings.TrimSpace(row.GroupKey))
		if err != nil {
			return result, err
		}
	}
	requestedPlatform := ""
	if len(preferredPlatform) > 0 {
		requestedPlatform = strings.ToLower(strings.TrimSpace(preferredPlatform[0]))
	}
	platform := ""
	if IsAllowedQuotaPlatform(requestedPlatform) {
		platform = requestedPlatform
	} else {
		platform, err = s.resolveLocalAccountPlatform(ctx, row, mapping)
		if err != nil {
			return result, err
		}
	}
	name := strings.TrimSpace(row.Name)
	if name == "" {
		name = strings.TrimSpace(row.UpstreamKey)
	}
	if name == "" {
		return result, infraerrors.BadRequest("SUPPLIER_ACCOUNT_NAME_MISSING", "上游账号缺少名称与标识，无法创建本地账号")
	}

	var groupIDs []int64
	if mapping != nil && mapping.LocalGroupID != nil && *mapping.LocalGroupID > 0 {
		groupIDs = []int64{*mapping.LocalGroupID}
	}

	// 防重入：同名同平台的候选本地账号若已存在，提示先手动绑定，避免一键创建出重复账号。
	bindable, err := s.dataRepo.ListBindableLocalAccounts(ctx, SupplierBindableLocalAccountListParams{
		ProviderID: row.ProviderID,
		Platform:   platform,
		Search:     name,
		Page:       1,
		PageSize:   50,
	})
	if err == nil {
		for _, candidate := range bindable.Items {
			if strings.EqualFold(strings.TrimSpace(candidate.Name), name) {
				return result, infraerrors.Conflict("SUPPLIER_LOCAL_ACCOUNT_DUPLICATE", "已存在同名本地账号，请直接绑定该账号而不是重复创建")
			}
		}
	}

	notes := strings.TrimSpace(row.Remark)
	created, err := s.localAccountAdmin.CreateAccount(ctx, &CreateAccountInput{
		Name:                 name,
		Notes:                &notes,
		Platform:             platform,
		Type:                 AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": apiKey, "base_url": baseURL, "pool_mode": true},
		Concurrency:          500,
		Priority:             10,
		GroupIDs:             groupIDs,
		SkipDefaultGroupBind: true,
	})
	if err != nil {
		return result, err
	}
	if err := s.dataRepo.SetAccountLocalMapping(ctx, row.ID, &created.ID); err != nil {
		return result, fmt.Errorf("bind created local account: %w", err)
	}
	// 人工选定的平台记到上游分组，供后续同分组账号自动推导；写回失败不影响已创建的账号。
	if requestedPlatform != "" && strings.TrimSpace(row.GroupKey) != "" {
		_ = s.dataRepo.SetUpstreamGroupPlatform(ctx, row.ProviderID, row.GroupKey, requestedPlatform)
	}
	result.LocalAccountID = created.ID
	result.LocalAccountName = created.Name
	result.Platform = platform
	result.GroupBound = len(groupIDs) > 0
	if result.GroupBound {
		result.Message = "本地账号已创建并绑定分组"
	} else {
		result.Message = "本地账号已创建（上游分组未映射本地分组，请手动绑定分组）"
	}
	return result, nil
}

// resolveLocalAccountPlatform 按「上游分组映射的本地分组平台 → 该供应商已匹配账号的有效平台」推导业务平台。
func (s *SupplierAccountMaintenanceService) resolveLocalAccountPlatform(ctx context.Context, row SupplierProviderAccount, mapping *SupplierProviderGroup) (string, error) {
	platform := strings.ToLower(strings.TrimSpace(row.EffectivePlatform))
	if IsAllowedQuotaPlatform(platform) {
		return platform, nil
	}
	if mapping != nil {
		candidate := strings.ToLower(strings.TrimSpace(mapping.EffectivePlatform))
		if IsAllowedQuotaPlatform(candidate) {
			return candidate, nil
		}
	}
	common, err := s.dataRepo.GetProviderCommonEffectivePlatform(ctx, row.ProviderID)
	if err != nil {
		return "", err
	}
	common = strings.ToLower(strings.TrimSpace(common))
	if IsAllowedQuotaPlatform(common) {
		return common, nil
	}
	return "", infraerrors.BadRequest("SUPPLIER_ACCOUNT_PLATFORM_UNRESOLVED", "无法推导业务平台，请先为该供应商配置分组映射或业务平台覆盖，再创建本地账号")
}
