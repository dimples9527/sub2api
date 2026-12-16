package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stubCheckInRepo struct {
	records map[int64][]CheckInRecord
}

func newStubCheckInRepo() *stubCheckInRepo {
	return &stubCheckInRepo{records: make(map[int64][]CheckInRecord)}
}

func (r *stubCheckInRepo) ListRecords(_ context.Context, userID int64) ([]CheckInRecord, error) {
	return append([]CheckInRecord(nil), r.records[userID]...), nil
}

func (r *stubCheckInRepo) ListRecentDatesByUsers(_ context.Context, userIDs []int64, _ string) (map[int64][]string, error) {
	result := make(map[int64][]string)
	for _, userID := range userIDs {
		for _, record := range r.records[userID] {
			result[userID] = append(result[userID], record.Date)
		}
	}
	return result, nil
}

func (r *stubCheckInRepo) InsertWithReward(_ context.Context, userID int64, date string, reward float64) (bool, error) {
	for _, record := range r.records[userID] {
		if record.Date == date {
			return false, nil
		}
	}
	r.records[userID] = append(r.records[userID], CheckInRecord{UserID: userID, Date: date, Reward: reward})
	return true, nil
}

func (r *stubCheckInRepo) Rank(_ context.Context, _ string, _ int) ([]CheckInRankRow, error) {
	return nil, nil
}

func (r *stubCheckInRepo) RankOfUser(_ context.Context, _ int64, _ string) (int, error) {
	return 0, nil
}

func checkInDateOffset(days int) string {
	return checkInDateKey(time.Now().AddDate(0, 0, days))
}

func TestCheckInServiceStatusAndCheckIn(t *testing.T) {
	repo := newStubCheckInRepo()
	svc := NewCheckInService(repo, nil, nil, nil)
	ctx := context.Background()

	status, err := svc.GetStatus(ctx, 1)
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if status.Streak != 0 || status.TotalDays != 0 || status.CheckedToday {
		t.Fatalf("unexpected initial status: %+v", status)
	}
	if status.NextMilestone == nil || status.NextMilestone.Day != 1 {
		t.Fatalf("unexpected next milestone: %+v", status.NextMilestone)
	}

	status, err = svc.CheckIn(ctx, 1)
	if err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if !status.CheckedToday || status.Streak != 1 || status.TotalDays != 1 {
		t.Fatalf("unexpected status after check-in: %+v", status)
	}
	if repo.records[1][0].Reward != 0.02 {
		t.Fatalf("reward = %v, want 0.02", repo.records[1][0].Reward)
	}

	if _, err := svc.CheckIn(ctx, 1); !errors.Is(err, ErrAlreadyCheckedIn) {
		t.Fatalf("second check-in error = %v, want ErrAlreadyCheckedIn", err)
	}
}

func TestCheckInServiceStreakBreaksOnMissingDay(t *testing.T) {
	repo := newStubCheckInRepo()
	repo.records[1] = []CheckInRecord{
		{Date: checkInDateOffset(-3), Reward: 0.02},
		{Date: checkInDateOffset(-1), Reward: 0.02},
	}
	svc := NewCheckInService(repo, nil, nil, nil)

	status, err := svc.GetStatus(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if status.Streak != 1 {
		t.Fatalf("streak = %d, want 1", status.Streak)
	}
}

func TestCheckInServiceMilestoneReward(t *testing.T) {
	repo := newStubCheckInRepo()
	for day := 1; day < 7; day++ {
		repo.records[1] = append(repo.records[1], CheckInRecord{
			Date: checkInDateOffset(-day), Reward: 0.02,
		})
	}
	svc := NewCheckInService(repo, nil, nil, nil)

	status, err := svc.CheckIn(context.Background(), 1)
	if err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if status.Streak != 7 {
		t.Fatalf("streak = %d, want 7", status.Streak)
	}
	if got := repo.records[1][6].Reward; got != 0.62 {
		t.Fatalf("day-7 reward = %v, want 0.62", got)
	}
}
