//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type handlerFeedbackRepo struct {
	items []service.FeedbackItem
}

func (r *handlerFeedbackRepo) Create(_ context.Context, item *service.FeedbackItem) error {
	item.ID = int64(len(r.items) + 1)
	item.Status = "pending"
	item.CreatedAt = time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	r.items = append(r.items, *item)
	return nil
}

func (r *handlerFeedbackRepo) ListByUser(_ context.Context, userID int64, limit int) ([]service.FeedbackItem, error) {
	out := make([]service.FeedbackItem, 0)
	for i := len(r.items) - 1; i >= 0 && len(out) < limit; i-- {
		if r.items[i].UserID == userID {
			out = append(out, r.items[i])
		}
	}
	return out, nil
}

func (r *handlerFeedbackRepo) ListPublic(_ context.Context, limit int) ([]service.FeedbackItem, error) {
	out := make([]service.FeedbackItem, 0)
	for i := len(r.items) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, r.items[i])
	}
	return out, nil
}

func (r *handlerFeedbackRepo) AdminList(_ context.Context, input service.FeedbackAdminListInput) ([]service.FeedbackItem, int64, error) {
	out := make([]service.FeedbackItem, 0)
	for i := len(r.items) - 1; i >= 0; i-- {
		item := r.items[i]
		if input.Status != "" && item.Status != input.Status {
			continue
		}
		if input.Category != "" && item.Category != input.Category {
			continue
		}
		if input.Keyword != "" && !strings.Contains(item.Content+item.Contact+item.Username, input.Keyword) {
			continue
		}
		out = append(out, item)
	}
	total := int64(len(out))
	start := (input.Page - 1) * input.PageSize
	if start < 0 || int64(start) >= total {
		return []service.FeedbackItem{}, total, nil
	}
	end := start + input.PageSize
	if int64(end) > total {
		end = int(total)
	}
	return out[start:end], total, nil
}

func (r *handlerFeedbackRepo) UpdateStatus(_ context.Context, id int64, status string) (bool, error) {
	for i := range r.items {
		if r.items[i].ID == id {
			r.items[i].Status = status
			return true, nil
		}
	}
	return false, nil
}

func TestFeedbackHandlerSubmitAndListMine(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &handlerFeedbackRepo{}
	h := NewFeedbackHandler(service.NewFeedbackService(repo))

	newContext := func(rec *httptest.ResponseRecorder, req *http.Request, userID int64) *gin.Context {
		c, _ := gin.CreateTestContext(rec)
		c.Request = req
		if userID > 0 {
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: userID})
		}
		return c
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/feedback", strings.NewReader(`{"category":"suggestion","content":"希望支持更多模型","contact":"me@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Submit(newContext(rec, req, 7))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "希望支持更多模型")
	require.Contains(t, rec.Body.String(), `"status":"pending"`)

	bad := httptest.NewRequest(http.MethodPost, "/api/v1/feedback", strings.NewReader(`{"category":"bad","content":"x"}`))
	bad.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	h.Submit(newContext(badRec, bad, 7))
	require.Equal(t, http.StatusBadRequest, badRec.Code)

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/feedback?scope=mine", nil)
	listRec := httptest.NewRecorder()
	h.List(newContext(listRec, listReq, 7))
	require.Equal(t, http.StatusOK, listRec.Code)
	require.Contains(t, listRec.Body.String(), "希望支持更多模型")

	noAuthRec := httptest.NewRecorder()
	h.List(newContext(noAuthRec, listReq, 0))
	require.Equal(t, http.StatusUnauthorized, noAuthRec.Code)
}

func TestFeedbackHandlerListAll(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &handlerFeedbackRepo{
		items: []service.FeedbackItem{
			{ID: 1, UserID: 7, Username: "alice", Category: "bug", Content: "我的反馈", Contact: "me@example.com", Status: "pending"},
			{ID: 2, UserID: 8, Username: "bob", Category: "suggestion", Content: "大家的反馈", Contact: "bob@example.com", Status: "resolved"},
		},
	}
	h := NewFeedbackHandler(service.NewFeedbackService(repo))

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/feedback", nil)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 7})
	h.List(c)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "大家的反馈")
	require.Contains(t, rec.Body.String(), `"username":"bob"`)
	require.NotContains(t, rec.Body.String(), "bob@example.com")
	require.Contains(t, rec.Body.String(), "me@example.com")
}

func TestFeedbackHandlerAdminListAndUpdateStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &handlerFeedbackRepo{
		items: []service.FeedbackItem{
			{ID: 1, UserID: 7, Username: "alice", Category: "bug", Content: "模型超时", Status: "pending"},
			{ID: 2, UserID: 8, Username: "bob", Category: "suggestion", Content: "增加模型", Status: "resolved"},
		},
	}
	h := NewFeedbackHandler(service.NewFeedbackService(repo))
	newContext := func(rec *httptest.ResponseRecorder, req *http.Request) *gin.Context {
		c, _ := gin.CreateTestContext(rec)
		c.Request = req
		return c
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/feedback?status=resolved&keyword=%E5%A2%9E%E5%8A%A0&page=1&page_size=20", nil)
	listRec := httptest.NewRecorder()
	h.AdminList(newContext(listRec, listReq))
	require.Equal(t, http.StatusOK, listRec.Code)
	require.Contains(t, listRec.Body.String(), "增加模型")
	require.Contains(t, listRec.Body.String(), `"total":1`)
	require.Contains(t, listRec.Body.String(), `"username":"bob"`)

	patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/feedback/1/status", strings.NewReader(`{"status":"processing"}`))
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(patchRec)
	c.Request = patchReq
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	h.AdminUpdateStatus(c)
	require.Equal(t, http.StatusOK, patchRec.Code)
	require.Contains(t, patchRec.Body.String(), `"status":"processing"`)
	require.Equal(t, "processing", repo.items[0].Status)

	badReq := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/feedback/1/status", strings.NewReader(`{"status":"invalid"}`))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(badRec)
	c2.Request = badReq
	c2.Params = gin.Params{{Key: "id", Value: "1"}}
	h.AdminUpdateStatus(c2)
	require.Equal(t, http.StatusBadRequest, badRec.Code)
}
