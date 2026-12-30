package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// 意见反馈支持的分类、状态与长度约束。
const (
	FeedbackCategorySuggestion = "suggestion"
	FeedbackCategoryBug        = "bug"
	FeedbackCategoryExperience = "experience"
	FeedbackCategoryOther      = "other"

	FeedbackStatusPending    = "pending"
	FeedbackStatusProcessing = "processing"
	FeedbackStatusResolved   = "resolved"
	FeedbackStatusClosed     = "closed"

	feedbackContentMaxRunes = 2000
	feedbackContactMaxRunes = 128
	feedbackKeywordMaxRunes = 100
	feedbackListLimit       = 50
	feedbackAdminPageSize   = 50
)

var (
	ErrInvalidFeedbackCategory      = errors.New("无效的意见反馈类型")
	ErrInvalidFeedbackContent       = errors.New("请填写反馈内容（最多 2000 字）")
	ErrFeedbackContactTooLong       = errors.New("联系方式最多 128 字")
	ErrFeedbackUserNotAuthenticated = errors.New("用户未登录")
	ErrInvalidFeedbackStatus        = errors.New("无效的意见反馈状态")
	ErrFeedbackNotFound             = errors.New("意见反馈记录不存在")
)

// FeedbackItem 是一条用户意见反馈记录。
type FeedbackItem struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username,omitempty"`
	Category  string    `json:"category"`
	Content   string    `json:"content"`
	Contact   string    `json:"contact"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// FeedbackSubmitInput 是提交意见反馈的请求参数。
type FeedbackSubmitInput struct {
	Category string `json:"category"`
	Content  string `json:"content"`
	Contact  string `json:"contact"`
}

// FeedbackAdminListInput 是管理端筛选意见反馈的请求参数。
type FeedbackAdminListInput struct {
	Status   string
	Category string
	Keyword  string
	Page     int
	PageSize int
}

// FeedbackRepository 定义意见反馈的持久化能力。
type FeedbackRepository interface {
	Create(ctx context.Context, item *FeedbackItem) error
	ListByUser(ctx context.Context, userID int64, limit int) ([]FeedbackItem, error)
	ListPublic(ctx context.Context, limit int) ([]FeedbackItem, error)
	AdminList(ctx context.Context, input FeedbackAdminListInput) ([]FeedbackItem, int64, error)
	UpdateStatus(ctx context.Context, id int64, status string) (bool, error)
}

// FeedbackService 处理意见反馈的校验与读写。
type FeedbackService struct {
	repo FeedbackRepository
}

func NewFeedbackService(repo FeedbackRepository) *FeedbackService {
	return &FeedbackService{repo: repo}
}

// Submit 校验并保存一条意见反馈。
func (s *FeedbackService) Submit(ctx context.Context, userID int64, input FeedbackSubmitInput) (*FeedbackItem, error) {
	if userID <= 0 {
		return nil, ErrFeedbackUserNotAuthenticated
	}

	category := strings.TrimSpace(input.Category)
	if category == "" {
		category = FeedbackCategorySuggestion
	}
	if !isValidFeedbackCategory(category) {
		return nil, ErrInvalidFeedbackCategory
	}

	content := strings.TrimSpace(input.Content)
	contentLen := utf8.RuneCountInString(content)
	if contentLen == 0 || contentLen > feedbackContentMaxRunes {
		return nil, ErrInvalidFeedbackContent
	}

	contact := strings.TrimSpace(input.Contact)
	if utf8.RuneCountInString(contact) > feedbackContactMaxRunes {
		return nil, ErrFeedbackContactTooLong
	}

	item := &FeedbackItem{
		UserID:   userID,
		Category: category,
		Content:  content,
		Contact:  contact,
		Status:   FeedbackStatusPending,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

// ListMine 返回当前用户最近提交的反馈记录。
func (s *FeedbackService) ListMine(ctx context.Context, userID int64) ([]FeedbackItem, error) {
	if userID <= 0 {
		return nil, ErrFeedbackUserNotAuthenticated
	}
	items, err := s.repo.ListByUser(ctx, userID, feedbackListLimit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []FeedbackItem{}
	}
	return items, nil
}

// ListAll 返回所有用户公开的反馈记录，联系方式仅对提交者本人可见。
func (s *FeedbackService) ListAll(ctx context.Context, viewerUserID int64) ([]FeedbackItem, error) {
	if viewerUserID <= 0 {
		return nil, ErrFeedbackUserNotAuthenticated
	}
	items, err := s.repo.ListPublic(ctx, feedbackListLimit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []FeedbackItem{}
	}
	for i := range items {
		if items[i].UserID != viewerUserID {
			items[i].Contact = ""
		}
	}
	return items, nil
}

// AdminList 供管理员按状态/类型/关键词分页查看全部反馈。
func (s *FeedbackService) AdminList(ctx context.Context, input FeedbackAdminListInput) ([]FeedbackItem, int64, error) {
	input.Status = strings.TrimSpace(input.Status)
	if input.Status != "" && !isValidFeedbackStatus(input.Status) {
		return nil, 0, ErrInvalidFeedbackStatus
	}
	input.Category = strings.TrimSpace(input.Category)
	if input.Category != "" && !isValidFeedbackCategory(input.Category) {
		return nil, 0, ErrInvalidFeedbackCategory
	}
	input.Keyword = strings.TrimSpace(input.Keyword)
	if utf8.RuneCountInString(input.Keyword) > feedbackKeywordMaxRunes {
		return nil, 0, errors.New("搜索关键词最多 100 字")
	}
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PageSize < 1 || input.PageSize > feedbackAdminPageSize {
		input.PageSize = feedbackAdminPageSize
	}

	items, total, err := s.repo.AdminList(ctx, input)
	if err != nil {
		return nil, 0, err
	}
	if items == nil {
		items = []FeedbackItem{}
	}
	return items, total, nil
}

// UpdateStatus 供管理员流转反馈处理状态。
func (s *FeedbackService) UpdateStatus(ctx context.Context, id int64, status string) (*FeedbackItem, error) {
	if id <= 0 {
		return nil, ErrFeedbackNotFound
	}
	status = strings.TrimSpace(status)
	if !isValidFeedbackStatus(status) {
		return nil, ErrInvalidFeedbackStatus
	}
	updated, err := s.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrFeedbackNotFound
	}
	return &FeedbackItem{ID: id, Status: status}, nil
}

func isValidFeedbackCategory(category string) bool {
	switch category {
	case FeedbackCategorySuggestion, FeedbackCategoryBug, FeedbackCategoryExperience, FeedbackCategoryOther:
		return true
	default:
		return false
	}
}

func isValidFeedbackStatus(status string) bool {
	switch status {
	case FeedbackStatusPending, FeedbackStatusProcessing, FeedbackStatusResolved, FeedbackStatusClosed:
		return true
	default:
		return false
	}
}
