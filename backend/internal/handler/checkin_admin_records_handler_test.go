//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type handlerCheckInReportRepo struct {
	recordItems       []service.CheckInAdminRecordItem
	recordTotal       int64
	recordFilter      service.CheckInAdminRecordFilter
	ledgerItems       []service.CheckInAdminLedgerItem
	ledgerTotal       int64
	ledgerFilter      service.CheckInAdminLedgerFilter
	compositionItems  []service.CheckInAdminCompositionItem
	compositionTotal  int64
	compositionFilter service.CheckInAdminLedgerFilter
}

func (r *handlerCheckInReportRepo) ListSuspiciousCandidates(context.Context, service.SuspiciousCheckInFilter) ([]service.SuspiciousCheckInUser, error) {
	return []service.SuspiciousCheckInUser{}, nil
}

func (r *handlerCheckInReportRepo) ListAllCheckInRecords(_ context.Context, filter service.CheckInAdminRecordFilter) ([]service.CheckInAdminRecordItem, int64, error) {
	r.recordFilter = filter
	return r.recordItems, r.recordTotal, nil
}

func (r *handlerCheckInReportRepo) ListAllPointsLedger(_ context.Context, filter service.CheckInAdminLedgerFilter) ([]service.CheckInAdminLedgerItem, int64, error) {
	r.ledgerFilter = filter
	return r.ledgerItems, r.ledgerTotal, nil
}

func (r *handlerCheckInReportRepo) ListAllPointsComposition(_ context.Context, filter service.CheckInAdminLedgerFilter) ([]service.CheckInAdminCompositionItem, int64, error) {
	r.compositionFilter = filter
	return r.compositionItems, r.compositionTotal, nil
}

func callAdminCheckInHandler(t *testing.T, h *CheckInHandler, method, url string, invoke func(*gin.Context)) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(method, url, nil)
	invoke(c)
	return recorder
}

func TestAdminCheckInRecordsEndpoint(t *testing.T) {
	reportRepo := &handlerCheckInReportRepo{
		recordItems: []service.CheckInAdminRecordItem{{
			ID:            9,
			UserID:        42,
			Email:         "alice@example.com",
			CheckinDate:   "2026-12-18",
			PointsAwarded: 80,
		}},
		recordTotal: 1,
	}
	svc := service.NewCheckInService(&handlerCheckInRepo{}, reportRepo, newHandlerSettingRepo(), nil)
	h := NewCheckInHandler(svc)

	url := "/api/v1/admin/settings/check-in/records?keyword=%2342&user_id=42&date_from=2026-12-01&date_to=2026-12-18&is_makeup=yes&page=2&page_size=10"
	recorder := callAdminCheckInHandler(t, h, http.MethodGet, url, h.ListAdminRecords)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var envelope struct {
		Code int                              `json:"code"`
		Data service.CheckInAdminRecordResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, int64(1), envelope.Data.Total)
	require.Equal(t, 2, envelope.Data.Page)
	require.Equal(t, 10, envelope.Data.PageSize)
	require.Len(t, envelope.Data.Items, 1)
	require.Equal(t, "alice@example.com", envelope.Data.Items[0].Email)

	require.Equal(t, "42", reportRepo.recordFilter.Keyword)
	require.Equal(t, int64(42), reportRepo.recordFilter.UserID)
	require.Equal(t, "2026-12-01", reportRepo.recordFilter.DateFrom)
	require.Equal(t, "2026-12-18", reportRepo.recordFilter.DateTo)
	require.Equal(t, "yes", reportRepo.recordFilter.IsMakeup)
	require.Equal(t, 2, reportRepo.recordFilter.Page)
	require.Equal(t, 10, reportRepo.recordFilter.PageSize)

	// 非法分页与筛选值回落到默认值。
	recorder = callAdminCheckInHandler(t, h, http.MethodGet,
		"/api/v1/admin/settings/check-in/records?page=abc&page_size=0&is_makeup=bad&user_id=-5", h.ListAdminRecords)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, 1, reportRepo.recordFilter.Page)
	require.Equal(t, 20, reportRepo.recordFilter.PageSize)
	require.Equal(t, "all", reportRepo.recordFilter.IsMakeup)
	require.Equal(t, int64(0), reportRepo.recordFilter.UserID)
}

func TestAdminCheckInPointsLedgerEndpoint(t *testing.T) {
	reportRepo := &handlerCheckInReportRepo{
		ledgerItems: []service.CheckInAdminLedgerItem{{
			ID:           5,
			UserID:       42,
			Email:        "alice@example.com",
			Delta:        -100,
			BalanceAfter: 30,
			Kind:         "redeem",
			Ref:          "redeem-1",
			Amount:       0.1,
		}},
		ledgerTotal: 1,
	}
	svc := service.NewCheckInService(&handlerCheckInRepo{}, reportRepo, newHandlerSettingRepo(), nil)
	h := NewCheckInHandler(svc)

	url := "/api/v1/admin/settings/check-in/points/ledger?user_id=42&kind=redeem&date_from=2026-12-01&date_to=2026-12-18&page=1&page_size=5"
	recorder := callAdminCheckInHandler(t, h, http.MethodGet, url, h.ListAdminPointsLedger)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var envelope struct {
		Code int                              `json:"code"`
		Data service.CheckInAdminLedgerResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, int64(1), envelope.Data.Total)
	require.Len(t, envelope.Data.Items, 1)
	require.Equal(t, "redeem", envelope.Data.Items[0].Kind)
	require.Equal(t, int64(-100), envelope.Data.Items[0].Delta)

	require.Equal(t, int64(42), reportRepo.ledgerFilter.UserID)
	require.Equal(t, "redeem", reportRepo.ledgerFilter.Kind)
	require.Equal(t, 1, reportRepo.ledgerFilter.Page)
	require.Equal(t, 5, reportRepo.ledgerFilter.PageSize)
}

func TestAdminCheckInPointsCompositionEndpoint(t *testing.T) {
	reportRepo := &handlerCheckInReportRepo{
		compositionItems: []service.CheckInAdminCompositionItem{{
			UserID:          42,
			Email:           "alice@example.com",
			Date:            "2026-12-18",
			CheckinPoints:   100,
			LuckyPoints:     50,
			FullMonthPoints: 200,
			MakeupPoints:    -30,
			RedeemPoints:    -100,
			NetPoints:       220,
		}},
		compositionTotal: 1,
	}
	svc := service.NewCheckInService(&handlerCheckInRepo{}, reportRepo, newHandlerSettingRepo(), nil)
	h := NewCheckInHandler(svc)

	url := "/api/v1/admin/settings/check-in/points/composition?user_id=42&date_from=2026-12-01&date_to=2026-12-18&page=1&page_size=15"
	recorder := callAdminCheckInHandler(t, h, http.MethodGet, url, h.ListAdminPointsComposition)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var envelope struct {
		Code int                                   `json:"code"`
		Data service.CheckInAdminCompositionResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, int64(1), envelope.Data.Total)
	require.Len(t, envelope.Data.Items, 1)
	item := envelope.Data.Items[0]
	require.Equal(t, int64(100), item.CheckinPoints)
	require.Equal(t, int64(50), item.LuckyPoints)
	require.Equal(t, int64(200), item.FullMonthPoints)
	require.Equal(t, int64(-30), item.MakeupPoints)
	require.Equal(t, int64(-100), item.RedeemPoints)
	require.Equal(t, int64(220), item.NetPoints)
	require.Equal(t, int64(42), reportRepo.compositionFilter.UserID)
	require.Equal(t, 15, reportRepo.compositionFilter.PageSize)
}

func TestAdminCheckInPointsLedgerAcceptsAllKinds(t *testing.T) {
	reportRepo := &handlerCheckInReportRepo{}
	svc := service.NewCheckInService(&handlerCheckInRepo{}, reportRepo, newHandlerSettingRepo(), nil)
	h := NewCheckInHandler(svc)

	for _, kind := range []string{"checkin", "lucky", "full_month", "makeup", "redeem"} {
		recorder := callAdminCheckInHandler(t, h, http.MethodGet,
			"/api/v1/admin/settings/check-in/points/ledger?kind="+kind, h.ListAdminPointsLedger)
		require.Equal(t, http.StatusOK, recorder.Code, kind+": "+recorder.Body.String())
		require.Equal(t, kind, reportRepo.ledgerFilter.Kind, kind)
	}
}
