package handler

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// FeedbackHandler 提供意见反馈的用户接口。
type FeedbackHandler struct {
	service *service.FeedbackService
}

func NewFeedbackHandler(service *service.FeedbackService) *FeedbackHandler {
	return &FeedbackHandler{service: service}
}

func (h *FeedbackHandler) currentUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

// Submit 提交一条意见反馈。
func (h *FeedbackHandler) Submit(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}

	var req service.FeedbackSubmitInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数格式错误")
		return
	}

	item, err := h.service.Submit(c.Request.Context(), userID, req)
	switch {
	case errors.Is(err, service.ErrInvalidFeedbackCategory),
		errors.Is(err, service.ErrInvalidFeedbackContent),
		errors.Is(err, service.ErrFeedbackContactTooLong):
		response.BadRequest(c, err.Error())
		return
	case err != nil:
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

// List 返回公开反馈列表；scope=mine 时仅返回当前用户提交的反馈。
func (h *FeedbackHandler) List(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}

	var (
		items []service.FeedbackItem
		err   error
	)
	if strings.EqualFold(strings.TrimSpace(c.Query("scope")), "mine") {
		items, err = h.service.ListMine(c.Request.Context(), userID)
	} else {
		items, err = h.service.ListAll(c.Request.Context(), userID)
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// AdminList 供管理员分页查看并筛选全部意见反馈。
func (h *FeedbackHandler) AdminList(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	input := service.FeedbackAdminListInput{
		Status:   strings.TrimSpace(c.Query("status")),
		Category: strings.TrimSpace(c.Query("category")),
		Keyword:  strings.TrimSpace(c.Query("keyword")),
		Page:     page,
		PageSize: pageSize,
	}

	items, total, err := h.service.AdminList(c.Request.Context(), input)
	switch {
	case errors.Is(err, service.ErrInvalidFeedbackStatus),
		errors.Is(err, service.ErrInvalidFeedbackCategory):
		response.BadRequest(c, err.Error())
		return
	case err != nil:
		response.ErrorFrom(c, err)
		return
	}

	pages := int(total) / input.PageSize
	if int(total)%input.PageSize > 0 {
		pages++
	}
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PageSize < 1 {
		input.PageSize = 50
	}
	response.Success(c, response.PaginatedData{
		Items:    items,
		Total:    total,
		Page:     input.Page,
		PageSize: input.PageSize,
		Pages:    pages,
	})
}

// AdminUpdateStatus 供管理员更新反馈处理状态。
func (h *FeedbackHandler) AdminUpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的反馈 ID")
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数格式错误")
		return
	}

	item, err := h.service.UpdateStatus(c.Request.Context(), id, req.Status)
	switch {
	case errors.Is(err, service.ErrInvalidFeedbackStatus):
		response.BadRequest(c, err.Error())
		return
	case errors.Is(err, service.ErrFeedbackNotFound):
		response.NotFound(c, err.Error())
		return
	case err != nil:
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}
