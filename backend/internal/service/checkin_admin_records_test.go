package service

import (
	"context"
	"testing"
)

func TestAdminCheckInFilterNormalization(t *testing.T) {
	recordFilter := normalizeAdminCheckInRecordFilter(CheckInAdminRecordFilter{
		Keyword:  "  #alice@example.com  ",
		UserID:   -1,
		DateFrom: "2026/12/01",
		DateTo:   "2026-12-18",
		IsMakeup: "invalid",
		Page:     0,
		PageSize: 999,
	})
	if recordFilter.Keyword != "alice@example.com" ||
		recordFilter.UserID != 0 ||
		recordFilter.DateFrom != "" ||
		recordFilter.DateTo != "2026-12-18" ||
		recordFilter.IsMakeup != "all" ||
		recordFilter.Page != 1 ||
		recordFilter.PageSize != 200 {
		t.Fatalf("unexpected normalized record filter: %+v", recordFilter)
	}

	ledgerFilter := normalizeAdminCheckInLedgerFilter(CheckInAdminLedgerFilter{
		Keyword:  "42",
		Kind:     "unknown",
		Page:     -3,
		PageSize: 0,
	})
	if ledgerFilter.Keyword != "42" || ledgerFilter.Kind != "all" || ledgerFilter.Page != 1 || ledgerFilter.PageSize != 20 {
		t.Fatalf("unexpected normalized ledger filter: %+v", ledgerFilter)
	}

	for _, kind := range []string{"checkin", "lucky", "full_month", "makeup", "redeem"} {
		if got := normalizeAdminCheckInLedgerFilter(CheckInAdminLedgerFilter{Kind: kind}).Kind; got != kind {
			t.Fatalf("kind %q normalized to %q, want preserved", kind, got)
		}
	}
}

func TestAdminCheckInListDelegatesNormalizedFilters(t *testing.T) {
	repo := &stubCheckInReportRepo{
		recordItems: []CheckInAdminRecordItem{{ID: 1, UserID: 7, CheckinDate: "2026-12-18", PointsAwarded: 80}},
		recordTotal: 1,
		ledgerItems: []CheckInAdminLedgerItem{{ID: 2, UserID: 7, Delta: 80, BalanceAfter: 80, Kind: "checkin"}},
		ledgerTotal: 1,
	}
	svc := NewCheckInService(newStubCheckInRepo(), repo, nil, nil)

	records, err := svc.ListAdminCheckInRecords(context.Background(), CheckInAdminRecordFilter{
		Keyword:  " #7 ",
		UserID:   7,
		IsMakeup: "yes",
		Page:     2,
		PageSize: 50,
	})
	if err != nil {
		t.Fatalf("ListAdminCheckInRecords: %v", err)
	}
	if records.Total != 1 || len(records.Items) != 1 || records.Page != 2 || records.PageSize != 50 {
		t.Fatalf("unexpected records result: %+v", records)
	}
	if repo.recordFilter.Keyword != "7" || repo.recordFilter.UserID != 7 || repo.recordFilter.IsMakeup != "yes" {
		t.Fatalf("filter not normalized before repo call: %+v", repo.recordFilter)
	}

	ledger, err := svc.ListAdminCheckInPointsLedger(context.Background(), CheckInAdminLedgerFilter{
		Kind:     "redeem",
		Page:     1,
		PageSize: 20,
	})
	if err != nil {
		t.Fatalf("ListAdminCheckInPointsLedger: %v", err)
	}
	if ledger.Total != 1 || len(ledger.Items) != 1 || repo.ledgerFilter.Kind != "redeem" {
		t.Fatalf("unexpected ledger result: %+v / filter %+v", ledger, repo.ledgerFilter)
	}

	repo.compositionItems = []CheckInAdminCompositionItem{{
		UserID:        7,
		Date:          "2026-12-18",
		CheckinPoints: 80,
		LuckyPoints:   20,
		NetPoints:     100,
	}}
	repo.compositionTotal = 1
	composition, err := svc.ListAdminCheckInPointsComposition(context.Background(), CheckInAdminLedgerFilter{
		Keyword:  " 7 ",
		UserID:   7,
		Kind:     "lucky",
		Page:     1,
		PageSize: 20,
	})
	if err != nil {
		t.Fatalf("ListAdminCheckInPointsComposition: %v", err)
	}
	if composition.Total != 1 || len(composition.Items) != 1 || composition.Items[0].NetPoints != 100 {
		t.Fatalf("unexpected composition result: %+v", composition)
	}
	if repo.compositionFilter.Kind != "all" || repo.compositionFilter.Keyword != "7" || repo.compositionFilter.UserID != 7 {
		t.Fatalf("composition filter should ignore kind and keep user filter: %+v", repo.compositionFilter)
	}
}
