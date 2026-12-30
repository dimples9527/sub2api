package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type feedbackRepoStub struct {
	items []FeedbackItem
	err   error
}

func (r *feedbackRepoStub) Create(_ context.Context, item *FeedbackItem) error {
	if r.err != nil {
		return r.err
	}
	item.ID = int64(len(r.items) + 1)
	item.Status = "pending"
	item.CreatedAt = time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	r.items = append(r.items, *item)
	return nil
}

func (r *feedbackRepoStub) ListByUser(_ context.Context, userID int64, limit int) ([]FeedbackItem, error) {
	if r.err != nil {
		return nil, r.err
	}
	out := make([]FeedbackItem, 0)
	for i := len(r.items) - 1; i >= 0 && len(out) < limit; i-- {
		if r.items[i].UserID == userID {
			out = append(out, r.items[i])
		}
	}
	return out, nil
}

func (r *feedbackRepoStub) ListPublic(_ context.Context, limit int) ([]FeedbackItem, error) {
	if r.err != nil {
		return nil, r.err
	}
	out := make([]FeedbackItem, 0)
	for i := len(r.items) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, r.items[i])
	}
	return out, nil
}

func (r *feedbackRepoStub) AdminList(_ context.Context, input FeedbackAdminListInput) ([]FeedbackItem, int64, error) {
	if r.err != nil {
		return nil, 0, r.err
	}
	out := make([]FeedbackItem, 0)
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
	if int64(start) >= total {
		return []FeedbackItem{}, total, nil
	}
	end := start + input.PageSize
	if int64(end) > total {
		end = int(total)
	}
	return out[start:end], total, nil
}

func (r *feedbackRepoStub) UpdateStatus(_ context.Context, id int64, status string) (bool, error) {
	for i := range r.items {
		if r.items[i].ID == id {
			r.items[i].Status = status
			r.items[i].UpdatedAt = time.Date(2026, 12, 30, 11, 0, 0, 0, time.UTC)
			return true, nil
		}
	}
	return false, nil
}

func TestFeedbackServiceSubmitAndListMine(t *testing.T) {
	repo := &feedbackRepoStub{}
	svc := NewFeedbackService(repo)
	ctx := context.Background()

	item, err := svc.Submit(ctx, 42, FeedbackSubmitInput{
		Category: FeedbackCategoryBug,
		Content:  "  模型响应偶尔超时  ",
		Contact:  "  user@example.com ",
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), item.ID)
	require.Equal(t, int64(42), item.UserID)
	require.Equal(t, FeedbackCategoryBug, item.Category)
	require.Equal(t, "模型响应偶尔超时", item.Content)
	require.Equal(t, "user@example.com", item.Contact)
	require.Equal(t, "pending", item.Status)

	_, err = svc.Submit(ctx, 42, FeedbackSubmitInput{Content: "默认分类"})
	require.NoError(t, err)
	require.Equal(t, FeedbackCategorySuggestion, repo.items[1].Category)

	items, err := svc.ListMine(ctx, 42)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, "默认分类", items[0].Content)

	other, err := svc.ListMine(ctx, 99)
	require.NoError(t, err)
	require.Empty(t, other)
}

func TestFeedbackServiceValidation(t *testing.T) {
	svc := NewFeedbackService(&feedbackRepoStub{})
	ctx := context.Background()

	_, err := svc.Submit(ctx, 0, FeedbackSubmitInput{Content: "内容"})
	require.ErrorIs(t, err, ErrFeedbackUserNotAuthenticated)

	_, err = svc.Submit(ctx, 1, FeedbackSubmitInput{Category: "unknown", Content: "内容"})
	require.ErrorIs(t, err, ErrInvalidFeedbackCategory)

	_, err = svc.Submit(ctx, 1, FeedbackSubmitInput{Content: "   "})
	require.ErrorIs(t, err, ErrInvalidFeedbackContent)

	_, err = svc.Submit(ctx, 1, FeedbackSubmitInput{Content: strings.Repeat("字", 2001)})
	require.ErrorIs(t, err, ErrInvalidFeedbackContent)

	_, err = svc.Submit(ctx, 1, FeedbackSubmitInput{Content: "内容", Contact: strings.Repeat("a", 129)})
	require.ErrorIs(t, err, ErrFeedbackContactTooLong)

	_, err = svc.ListMine(ctx, 0)
	require.True(t, errors.Is(err, ErrFeedbackUserNotAuthenticated))

	_, err = svc.ListAll(ctx, 0)
	require.ErrorIs(t, err, ErrFeedbackUserNotAuthenticated)
}

func TestFeedbackServiceListAllHidesOtherContacts(t *testing.T) {
	repo := &feedbackRepoStub{}
	svc := NewFeedbackService(repo)
	ctx := context.Background()

	_, err := svc.Submit(ctx, 42, FeedbackSubmitInput{Content: "我的建议", Contact: "mine@example.com"})
	require.NoError(t, err)
	_, err = svc.Submit(ctx, 99, FeedbackSubmitInput{Content: "别人的建议", Contact: "other@example.com"})
	require.NoError(t, err)
	repo.items[0].Username = "alice"
	repo.items[1].Username = "bob"

	items, err := svc.ListAll(ctx, 42)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, "别人的建议", items[0].Content)
	require.Equal(t, "bob", items[0].Username)
	require.Empty(t, items[0].Contact)
	require.Equal(t, "我的建议", items[1].Content)
	require.Equal(t, "alice", items[1].Username)
	require.Equal(t, "mine@example.com", items[1].Contact)
}

func TestFeedbackServiceAdminListAndUpdateStatus(t *testing.T) {
	repo := &feedbackRepoStub{}
	svc := NewFeedbackService(repo)
	ctx := context.Background()

	_, err := svc.Submit(ctx, 1, FeedbackSubmitInput{Category: FeedbackCategoryBug, Content: "模型超时"})
	require.NoError(t, err)
	_, err = svc.Submit(ctx, 2, FeedbackSubmitInput{Category: FeedbackCategorySuggestion, Content: "增加模型"})
	require.NoError(t, err)
	_, err = repo.UpdateStatus(ctx, 1, FeedbackStatusResolved)
	require.NoError(t, err)

	items, total, err := svc.AdminList(ctx, FeedbackAdminListInput{Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Equal(t, int64(2), total)
	require.Len(t, items, 2)

	items, total, err = svc.AdminList(ctx, FeedbackAdminListInput{Status: FeedbackStatusResolved, Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Equal(t, "模型超时", items[0].Content)

	items, total, err = svc.AdminList(ctx, FeedbackAdminListInput{Category: FeedbackCategorySuggestion, Keyword: "增加", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Equal(t, "增加模型", items[0].Content)

	_, _, err = svc.AdminList(ctx, FeedbackAdminListInput{Status: "invalid"})
	require.ErrorIs(t, err, ErrInvalidFeedbackStatus)
	_, _, err = svc.AdminList(ctx, FeedbackAdminListInput{Category: "invalid"})
	require.ErrorIs(t, err, ErrInvalidFeedbackCategory)
	_, _, err = svc.AdminList(ctx, FeedbackAdminListInput{Keyword: strings.Repeat("字", 101)})
	require.Error(t, err)

	updated, err := svc.UpdateStatus(ctx, 2, FeedbackStatusProcessing)
	require.NoError(t, err)
	require.Equal(t, FeedbackStatusProcessing, updated.Status)
	require.Equal(t, FeedbackStatusProcessing, repo.items[1].Status)

	_, err = svc.UpdateStatus(ctx, 2, "unknown")
	require.ErrorIs(t, err, ErrInvalidFeedbackStatus)
	_, err = svc.UpdateStatus(ctx, 999, FeedbackStatusResolved)
	require.ErrorIs(t, err, ErrFeedbackNotFound)
}
