package repository

import (
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestBuildAdminCheckInRecordWhere(t *testing.T) {
	where, args := buildAdminCheckInRecordWhere(service.CheckInAdminRecordFilter{
		Keyword:  "42",
		UserID:   42,
		DateFrom: "2026-12-01",
		DateTo:   "2026-12-18",
		IsMakeup: "yes",
	})
	if len(args) != 5 {
		t.Fatalf("args len = %d, want 5: %#v", len(args), args)
	}
	if args[0] != int64(42) || args[1] != int64(42) || args[2] != "%42%" ||
		args[3] != "2026-12-01" || args[4] != "2026-12-18" {
		t.Fatalf("unexpected args: %#v", args)
	}
	for _, want := range []string{
		"r.user_id = $1",
		"(r.user_id = $2 OR u.email ILIKE $3 OR u.username ILIKE $3)",
		"r.checkin_date >= $4::date",
		"r.checkin_date <= $5::date",
		"r.is_makeup = TRUE",
	} {
		if !strings.Contains(where, want) {
			t.Fatalf("where %q missing %q", where, want)
		}
	}

	where, args = buildAdminCheckInRecordWhere(service.CheckInAdminRecordFilter{
		Keyword:  "a%b_c",
		IsMakeup: "no",
	})
	if len(args) != 1 || args[0] != "%a\\%b\\_c%" {
		t.Fatalf("keyword wildcard should be escaped, args: %#v", args)
	}
	if strings.Contains(where, "user_id = $") || !strings.Contains(where, "r.is_makeup = FALSE") {
		t.Fatalf("unexpected non-numeric keyword where: %q", where)
	}
}

func TestBuildAdminCheckInLedgerWhere(t *testing.T) {
	where, args := buildAdminCheckInLedgerWhere(service.CheckInAdminLedgerFilter{
		Keyword:  "alice",
		UserID:   7,
		Kind:     "redeem",
		DateFrom: "2026-12-01",
		DateTo:   "2026-12-18",
	})
	if len(args) != 5 {
		t.Fatalf("args len = %d, want 5: %#v", len(args), args)
	}
	if args[0] != int64(7) || args[1] != "%alice%" || args[2] != "redeem" ||
		args[3] != "2026-12-01" || args[4] != "2026-12-18" {
		t.Fatalf("unexpected args: %#v", args)
	}
	for _, want := range []string{
		"l.user_id = $1",
		"(u.email ILIKE $2 OR u.username ILIKE $2)",
		"l.kind = $3",
		"l.created_at >= ($4::date)::timestamp AT TIME ZONE 'Asia/Shanghai'",
		"l.created_at < (($5::date + 1)::timestamp AT TIME ZONE 'Asia/Shanghai')",
	} {
		if !strings.Contains(where, want) {
			t.Fatalf("where %q missing %q", where, want)
		}
	}

	where, args = buildAdminCheckInLedgerWhere(service.CheckInAdminLedgerFilter{Kind: "full_month"})
	if len(args) != 1 || args[0] != "full_month" || !strings.Contains(where, "l.kind = $1") {
		t.Fatalf("unexpected full_month filter where=%q args=%#v", where, args)
	}
}
