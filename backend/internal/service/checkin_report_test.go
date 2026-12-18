package service

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
)

type stubCheckInReportRepo struct {
	rows              []SuspiciousCheckInUser
	recordItems       []CheckInAdminRecordItem
	recordTotal       int64
	recordFilter      CheckInAdminRecordFilter
	ledgerItems       []CheckInAdminLedgerItem
	ledgerTotal       int64
	ledgerFilter      CheckInAdminLedgerFilter
	compositionItems  []CheckInAdminCompositionItem
	compositionTotal  int64
	compositionFilter CheckInAdminLedgerFilter
}

func (r *stubCheckInReportRepo) ListSuspiciousCandidates(_ context.Context, _ SuspiciousCheckInFilter) ([]SuspiciousCheckInUser, error) {
	return append([]SuspiciousCheckInUser(nil), r.rows...), nil
}

func (r *stubCheckInReportRepo) ListAllCheckInRecords(_ context.Context, filter CheckInAdminRecordFilter) ([]CheckInAdminRecordItem, int64, error) {
	r.recordFilter = filter
	return append([]CheckInAdminRecordItem(nil), r.recordItems...), r.recordTotal, nil
}

func (r *stubCheckInReportRepo) ListAllPointsLedger(_ context.Context, filter CheckInAdminLedgerFilter) ([]CheckInAdminLedgerItem, int64, error) {
	r.ledgerFilter = filter
	return append([]CheckInAdminLedgerItem(nil), r.ledgerItems...), r.ledgerTotal, nil
}

func (r *stubCheckInReportRepo) ListAllPointsComposition(_ context.Context, filter CheckInAdminLedgerFilter) ([]CheckInAdminCompositionItem, int64, error) {
	r.compositionFilter = filter
	return append([]CheckInAdminCompositionItem(nil), r.compositionItems...), r.compositionTotal, nil
}

func TestSuspiciousCheckInFilterNormalization(t *testing.T) {
	got := normalizeSuspiciousFilter(SuspiciousCheckInFilter{WindowDays: 0, MinCheckins: 999, Page: 0, PageSize: 999})
	if got.WindowDays != 30 || got.MinCheckins != 25 || got.Page != 1 || got.PageSize != 20 {
		t.Fatalf("unexpected normalized filter: %+v", got)
	}
	if got.RechargeState != "all" {
		t.Fatalf("recharge state = %q, want all", got.RechargeState)
	}
}

func TestSuspiciousCheckInUsersAndExport(t *testing.T) {
	base := newStubCheckInRepo()
	// 用户 1：近 30 天签到 26 天；用户 2：近 30 天 20 次但连续 8 天；用户 3：低频。
	for i := 0; i < 26; i++ {
		base.records[1] = append(base.records[1], CheckInRecord{Date: checkInDateOffset(-i)})
	}
	for i := 0; i < 8; i++ {
		base.records[2] = append(base.records[2], CheckInRecord{Date: checkInDateOffset(-i)})
	}
	base.records[3] = []CheckInRecord{{Date: checkInDateOffset(-3)}}

	report := &stubCheckInReportRepo{
		rows: []SuspiciousCheckInUser{
			{UserID: 1, Email: "a@example.com", TotalRecharged: 0, Balance: 5, Checkins: 26},
			{UserID: 2, Email: "b@example.com", TotalRecharged: 100, Balance: 0, Checkins: 20},
			{UserID: 3, Email: "c@example.com", TotalRecharged: 100, Balance: 20, Checkins: 3},
		},
	}
	svc := NewCheckInService(base, report, nil, nil)

	result, err := svc.GetSuspiciousCheckInUsers(context.Background(), SuspiciousCheckInFilter{})
	if err != nil {
		t.Fatalf("GetSuspiciousCheckInUsers: %v", err)
	}
	if len(result.Items) != 2 || result.Total != 2 {
		t.Fatalf("items = %d total = %d, want 2/2 (low-frequency user should be filtered)", len(result.Items), result.Total)
	}
	if result.Items[0].RechargeState != "never" || result.Items[1].RechargeState != "exhausted" {
		t.Fatalf("unexpected states: %+v", result.Items)
	}
	if result.Items[1].Streak != 8 {
		t.Fatalf("streak = %d, want 8", result.Items[1].Streak)
	}

	csvData, err := svc.ExportSuspiciousCheckInUsers(context.Background(), SuspiciousCheckInFilter{})
	if err != nil {
		t.Fatalf("ExportSuspiciousCheckInUsers: %v", err)
	}
	if !bytes.HasPrefix(csvData, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("CSV should start with UTF-8 BOM")
	}
	if !strings.Contains(string(csvData), "a@example.com") || strings.Contains(string(csvData), "c@example.com") {
		t.Fatalf("unexpected CSV content: %s", csvData)
	}
}

// 验证分页总数与精筛结果一致，且导出覆盖全部命中用户，不受分页截断。
func TestSuspiciousCheckInPaginationAndExport(t *testing.T) {
	base := newStubCheckInRepo()
	rows := make([]SuspiciousCheckInUser, 0, 12)
	for i := 0; i < 12; i++ {
		id := int64(100 + i)
		for d := 0; d < 26; d++ {
			base.records[id] = append(base.records[id], CheckInRecord{Date: checkInDateOffset(-d)})
		}
		rows = append(rows, SuspiciousCheckInUser{UserID: id, Email: fmt.Sprintf("u%d@example.com", i), TotalRecharged: 0, Balance: 1, Checkins: 26})
	}
	report := &stubCheckInReportRepo{rows: rows}
	svc := NewCheckInService(base, report, nil, nil)

	page1, err := svc.GetSuspiciousCheckInUsers(context.Background(), SuspiciousCheckInFilter{Page: 1, PageSize: 5})
	if err != nil {
		t.Fatalf("page1: %v", err)
	}
	if page1.Total != 12 || len(page1.Items) != 5 {
		t.Fatalf("page1 total=%d items=%d, want 12/5", page1.Total, len(page1.Items))
	}
	page3, err := svc.GetSuspiciousCheckInUsers(context.Background(), SuspiciousCheckInFilter{Page: 3, PageSize: 5})
	if err != nil {
		t.Fatalf("page3: %v", err)
	}
	if page3.Total != 12 || len(page3.Items) != 2 {
		t.Fatalf("page3 total=%d items=%d, want 12/2", page3.Total, len(page3.Items))
	}

	csvData, err := svc.ExportSuspiciousCheckInUsers(context.Background(), SuspiciousCheckInFilter{})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	lineCount := strings.Count(string(csvData), "\n")
	if lineCount != 13 { // 1 表头 + 12 数据行
		t.Fatalf("export lines = %d, want 13", lineCount)
	}
}
