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
