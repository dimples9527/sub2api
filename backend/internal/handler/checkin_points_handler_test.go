//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type handlerCheckInRepo struct {
	records  map[int64][]service.CheckInRecord
	points   map[int64]int64
	balances map[int64]float64
}

func (r *handlerCheckInRepo) ListRecords(_ context.Context, userID int64) ([]service.CheckInRecord, error) {
	return append([]service.CheckInRecord(nil), r.records[userID]...), nil
}
func (r *handlerCheckInRepo) ListRecentDatesByUsers(context.Context, []int64, string) (map[int64][]string, error) {
	return map[int64][]string{}, nil
}
func (r *handlerCheckInRepo) CheckInWithPoints(_ context.Context, userID int64, date string, points int64) (bool, error) {
	for _, record := range r.records[userID] {
		if record.Date == date {
			return false, nil
		}
	}
	r.records[userID] = append(r.records[userID], service.CheckInRecord{UserID: userID, Date: date, PointsAwarded: points})
	r.points[userID] += points
	return true, nil
}
func (r *handlerCheckInRepo) GetPointsBalance(_ context.Context, userID int64) (int64, error) {
	return r.points[userID], nil
}
func (r *handlerCheckInRepo) RedeemPoints(_ context.Context, userID int64, points int64, pointsPerUnit int64, _ string) (int64, float64, float64, error) {
	if r.points[userID] < points {
		return 0, 0, 0, service.ErrCheckInPointsInsufficient
	}
	r.points[userID] -= points
	amount := float64(points) / float64(pointsPerUnit)
	r.balances[userID] += amount
	return r.points[userID], amount, r.balances[userID], nil
}
func (r *handlerCheckInRepo) MakeupCheckIn(_ context.Context, userID int64, date string, cost int64, _ int, _ map[string]bool) (service.MakeupResult, error) {
	for _, rec := range r.records[userID] {
		if rec.Date == date {
			return service.MakeupResult{}, service.ErrMakeupAlreadyChecked
		}
	}
	if r.points[userID] < cost {
		return service.MakeupResult{}, service.ErrCheckInPointsInsufficient
	}
	r.points[userID] -= cost
	return service.MakeupResult{Date: date, PointsCost: cost, PointsBalance: r.points[userID], MakeupsUsed: 1}, nil
}
func (r *handlerCheckInRepo) CountMakeupsInMonth(_ context.Context, _ int64, _ string) (int, error) {
	return 0, nil
}
func (r *handlerCheckInRepo) ApplyLuckyDraw(_ context.Context, userID int64, _ string, base int64, mult float64) (int64, error) {
	extra := int64(float64(base) * (mult - 1))
	r.points[userID] += extra
	return extra, nil
}
func (r *handlerCheckInRepo) HasLuckyDraw(_ context.Context, _ int64, _ string) (bool, error) {
	return false, nil
}
func (r *handlerCheckInRepo) GrantFullMonthReward(_ context.Context, userID int64, _ string, points int64) (bool, error) {
	r.points[userID] += points
	return true, nil
}
func (r *handlerCheckInRepo) ListCheckInDates(_ context.Context, userID int64) ([]string, error) {
	dates := make([]string, 0, len(r.records[userID]))
	for _, rec := range r.records[userID] {
		dates = append(dates, rec.Date)
	}
	return dates, nil
}
func (r *handlerCheckInRepo) ListPointsLedger(_ context.Context, _ int64, offset, limit int) ([]service.CheckInPointsLedgerEntry, int64, error) {
	return []service.CheckInPointsLedgerEntry{}, 0, nil
}
func (r *handlerCheckInRepo) PointsLedgerSummary(_ context.Context, userID int64) (int64, int64, int64, error) {
	return r.points[userID], 0, 0, nil
}
func (r *handlerCheckInRepo) ListUserIdentities(context.Context, []int64) (map[int64]service.CheckInUserIdentity, error) {
	return map[int64]service.CheckInUserIdentity{}, nil
}
func (r *handlerCheckInRepo) Rank(context.Context, string, int) ([]service.CheckInRankRow, error) {
	return nil, nil
}
func (r *handlerCheckInRepo) RankOfUser(context.Context, int64, string) (int, error) {
	return 0, nil
}

func doCheckInRedeemRequest(t *testing.T, h *CheckInHandler, userID int64, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/check-in/points/redeem", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	if userID > 0 {
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: userID})
	}
	h.RedeemPoints(c)
	return recorder
}

func TestCheckInRedeemPointsEndpoint(t *testing.T) {
	repo := &handlerCheckInRepo{
		records:  map[int64][]service.CheckInRecord{},
		points:   map[int64]int64{7: 250},
		balances: map[int64]float64{},
	}
	svc := service.NewCheckInService(repo, nil, newHandlerSettingRepo(), nil)
	h := NewCheckInHandler(svc)

	// 未登录 → 401
	recorder := doCheckInRedeemRequest(t, h, 0, `{"points":100}`)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)

	// 参数校验（最低/步长/不足）
	for _, tc := range []struct {
		body string
		want string
	}{
		{`{"points":50}`, "最低兑换 100 积分"},
		{`{"points":150}`, "整数倍"},
		{`{"points":500}`, "积分不足"},
	} {
		recorder = doCheckInRedeemRequest(t, h, 7, tc.body)
		require.Equal(t, http.StatusBadRequest, recorder.Code, tc.body)
		require.Contains(t, recorder.Body.String(), tc.want, tc.body)
	}

	// 正常兑换
	recorder = doCheckInRedeemRequest(t, h, 7, `{"points":100}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			PointsDeducted int64   `json:"points_deducted"`
			AmountAdded    float64 `json:"amount_added"`
			PointsBalance  int64   `json:"points_balance"`
			Balance        float64 `json:"balance"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, int64(100), envelope.Data.PointsDeducted)
	require.InDelta(t, 0.1, envelope.Data.AmountAdded, 1e-9)
	require.Equal(t, int64(150), envelope.Data.PointsBalance)
	require.InDelta(t, 0.1, envelope.Data.Balance, 1e-9)

	// 非法请求体 → 400
	recorder = doCheckInRedeemRequest(t, h, 7, `{"points":"abc"}`)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestCheckInPointsLedgerEndpoint(t *testing.T) {
	repo := &handlerCheckInRepo{
		records:  map[int64][]service.CheckInRecord{},
		points:   map[int64]int64{7: 2350},
		balances: map[int64]float64{},
	}
	svc := service.NewCheckInService(repo, nil, newHandlerSettingRepo(), nil)
	h := NewCheckInHandler(svc)

	call := func(userID int64, query string) *httptest.ResponseRecorder {
		t.Helper()
		gin.SetMode(gin.TestMode)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		url := "/api/v1/check-in/points/ledger"
		if query != "" {
			url += "?" + query
		}
		c.Request = httptest.NewRequest(http.MethodGet, url, nil)
		if userID > 0 {
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: userID})
		}
		h.GetPointsLedger(c)
		return recorder
	}

	// 未登录 → 401
	require.Equal(t, http.StatusUnauthorized, call(0, "").Code)

	// 正常返回，含三项汇总与空列表
	recorder := call(7, "page=1&page_size=20")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Items          []service.CheckInPointsLedgerEntry `json:"items"`
			Total          int64                              `json:"total"`
			Page           int                                `json:"page"`
			PageSize       int                                `json:"page_size"`
			PointsBalance  int64                              `json:"points_balance"`
			PointsEarned   int64                              `json:"points_earned"`
			PointsRedeemed int64                              `json:"points_redeemed"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, 1, envelope.Data.Page)
	require.Equal(t, 20, envelope.Data.PageSize)
	require.Equal(t, int64(2350), envelope.Data.PointsBalance)
	require.NotNil(t, envelope.Data.Items)
}
