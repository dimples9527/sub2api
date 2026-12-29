package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type supplierAccountMaintenanceHandlerStub struct {
	remarkResult         service.SupplierAccountRemarkSyncResult
	remarkErr            error
	batchRemarkResult    service.SupplierAccountRemarkBatchSyncResult
	batchRemarkErr       error
	calledBatchRemarkIDs []int64
	createResult         service.SupplierLocalAccountCreateResult
	createErr            error
	calledRemarkID       int64
	calledCreateID       int64
	calledCreatePlatform string
}

func (s *supplierAccountMaintenanceHandlerStub) SyncAccountRemark(_ context.Context, accountID int64) (service.SupplierAccountRemarkSyncResult, error) {
	s.calledRemarkID = accountID
	return s.remarkResult, s.remarkErr
}

func (s *supplierAccountMaintenanceHandlerStub) BatchSyncAccountRemark(_ context.Context, accountIDs []int64) (service.SupplierAccountRemarkBatchSyncResult, error) {
	s.calledBatchRemarkIDs = accountIDs
	return s.batchRemarkResult, s.batchRemarkErr
}

func (s *supplierAccountMaintenanceHandlerStub) CreateLocalAccount(_ context.Context, accountID int64, preferredPlatform ...string) (service.SupplierLocalAccountCreateResult, error) {
	s.calledCreateID = accountID
	if len(preferredPlatform) > 0 {
		s.calledCreatePlatform = preferredPlatform[0]
	}
	return s.createResult, s.createErr
}

func newSupplierAccountMaintenanceTestRouter(stub *supplierAccountMaintenanceHandlerStub) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewSupplierProviderSyncHandler(nil, nil)
	h.SetAccountMaintenance(stub)
	r.POST("/account-remark-sync/:id", h.SyncAccountRemark)
	r.POST("/account-remark-sync-batch", h.BatchSyncAccountRemark)
	r.POST("/account-local-create/:id", h.CreateLocalAccount)
	return r
}

func TestSupplierAccountMaintenanceHandlerSyncRemark(t *testing.T) {
	stub := &supplierAccountMaintenanceHandlerStub{
		remarkResult: service.SupplierAccountRemarkSyncResult{
			AccountID: 10, LocalAccountID: 88, Remark: "VIP 专线", Status: "synced", Message: "备注已同步到本地账号",
		},
	}
	r := newSupplierAccountMaintenanceTestRouter(stub)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/account-remark-sync/10", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, int64(10), stub.calledRemarkID)
	require.Contains(t, rec.Body.String(), "VIP 专线")
}

func TestSupplierAccountMaintenanceHandlerCreateLocalAccount(t *testing.T) {
	stub := &supplierAccountMaintenanceHandlerStub{
		createResult: service.SupplierLocalAccountCreateResult{
			AccountID: 11, LocalAccountID: 99, LocalAccountName: "上游账号B", Platform: service.PlatformAnthropic,
			GroupBound: true, Message: "本地账号已创建并绑定分组",
		},
	}
	r := newSupplierAccountMaintenanceTestRouter(stub)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/account-local-create/11", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, int64(11), stub.calledCreateID)
	require.Empty(t, stub.calledCreatePlatform)
	require.Contains(t, rec.Body.String(), "本地账号已创建并绑定分组")

	stub.calledCreateID = 0
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/account-local-create/11", strings.NewReader(`{"platform":"anthropic"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, int64(11), stub.calledCreateID)
	require.Equal(t, "anthropic", stub.calledCreatePlatform)
}

func TestSupplierAccountMaintenanceHandlerRejectsInvalidID(t *testing.T) {
	stub := &supplierAccountMaintenanceHandlerStub{}
	r := newSupplierAccountMaintenanceTestRouter(stub)
	for _, path := range []string{"/account-remark-sync/0", "/account-local-create/abc"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		require.Equal(t, http.StatusBadRequest, rec.Code, path)
	}
	require.Zero(t, stub.calledRemarkID)
	require.Zero(t, stub.calledCreateID)
}

func TestSupplierAccountMaintenanceHandlerBatchSyncRemark(t *testing.T) {
	stub := &supplierAccountMaintenanceHandlerStub{
		batchRemarkResult: service.SupplierAccountRemarkBatchSyncResult{
			Total: 2, Synced: 1, Skipped: 1,
			Items: []service.SupplierAccountRemarkSyncResult{
				{AccountID: 10, Status: "synced", Remark: "VIP 专线"},
				{AccountID: 11, Status: "skipped", Message: "上游分组描述为空，未覆盖本地备注"},
			},
		},
	}
	r := newSupplierAccountMaintenanceTestRouter(stub)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/account-remark-sync-batch", strings.NewReader(`{"account_ids":[10,11]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, []int64{10, 11}, stub.calledBatchRemarkIDs)
	require.Contains(t, rec.Body.String(), "VIP 专线")

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/account-remark-sync-batch", strings.NewReader(`{"account_ids":[]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Empty(t, stub.calledBatchRemarkIDs)
}
