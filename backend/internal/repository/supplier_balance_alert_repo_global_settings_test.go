package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestResolveSupplierBalanceDepletionEffective(t *testing.T) {
	global := service.SupplierBalanceDepletionGlobalSettings{
		Enabled:          true,
		WindowSeconds:    600,
		DepletionMinutes: 15,
		MinDrop:          decimal.NewFromInt(2),
	}
	trueVal := true
	falseVal := false
	windowOverride := 300
	minutesOverride := 5
	minDropOverride := decimal.NewFromInt(10)

	cases := []struct {
		name        string
		global      service.SupplierBalanceDepletionGlobalSettings
		item        service.SupplierBalanceAlertConfig
		wantEnabled bool
		wantWindow  int
		wantMinutes int
		wantMinDrop string
	}{
		{
			name:        "inherit global",
			global:      global,
			item:        service.SupplierBalanceAlertConfig{},
			wantEnabled: true, wantWindow: 600, wantMinutes: 15, wantMinDrop: "2",
		},
		{
			name:        "global off vetoes forced enable",
			global:      service.SupplierBalanceDepletionGlobalSettings{Enabled: false, WindowSeconds: 600, DepletionMinutes: 15, MinDrop: decimal.NewFromInt(2)},
			item:        service.SupplierBalanceAlertConfig{DepletionEnabledOverride: &trueVal},
			wantEnabled: false, wantWindow: 600, wantMinutes: 15, wantMinDrop: "2",
		},
		{
			name:        "force disable while global on",
			global:      global,
			item:        service.SupplierBalanceAlertConfig{DepletionEnabledOverride: &falseVal},
			wantEnabled: false, wantWindow: 600, wantMinutes: 15, wantMinDrop: "2",
		},
		{
			name:   "override all three parameters",
			global: global,
			item: service.SupplierBalanceAlertConfig{
				DepletionEnabledOverride:       &trueVal,
				DepletionWindowSecondsOverride: &windowOverride,
				DepletionMinutesOverride:       &minutesOverride,
				DepletionMinDropOverride:       &minDropOverride,
			},
			wantEnabled: true, wantWindow: 300, wantMinutes: 5, wantMinDrop: "10",
		},
		{
			name:   "partial parameter override",
			global: global,
			item: service.SupplierBalanceAlertConfig{
				DepletionMinutesOverride: &minutesOverride,
			},
			wantEnabled: true, wantWindow: 600, wantMinutes: 5, wantMinDrop: "2",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := tc.item
			resolveSupplierBalanceDepletionEffective(&item, tc.global)
			require.Equal(t, tc.wantEnabled, item.DepletionEnabled)
			require.Equal(t, tc.wantWindow, item.DepletionWindowSeconds)
			require.Equal(t, tc.wantMinutes, item.DepletionMinutes)
			require.Equal(t, tc.wantMinDrop, item.DepletionMinDrop.String())
		})
	}
}

func TestSupplierBalanceAlertRepositoryGlobalSettingsReadWrite(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	now := time.Now()
	repo := &supplierBalanceAlertRepository{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT enabled, window_seconds, depletion_minutes, min_drop, updated_at FROM supplier_balance_depletion_settings WHERE id = 1`)).
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "window_seconds", "depletion_minutes", "min_drop", "updated_at"}).
			AddRow(true, 600, 15, "2.5", now))
	settings, err := repo.GetDepletionGlobalSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.Enabled)
	require.Equal(t, 600, settings.WindowSeconds)
	require.Equal(t, 15, settings.DepletionMinutes)
	require.Equal(t, "2.5", settings.MinDrop.String())

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO supplier_balance_depletion_settings`)).
		WithArgs(false, 900, 30, "3").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT enabled, window_seconds, depletion_minutes, min_drop, updated_at FROM supplier_balance_depletion_settings WHERE id = 1`)).
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "window_seconds", "depletion_minutes", "min_drop", "updated_at"}).
			AddRow(false, 900, 30, "3", now))
	saved, err := repo.UpsertDepletionGlobalSettings(context.Background(), service.SupplierBalanceDepletionGlobalSettingsInput{
		Enabled: false, WindowSeconds: 900, DepletionMinutes: 30, MinDrop: "3",
	})
	require.NoError(t, err)
	require.False(t, saved.Enabled)
	require.Equal(t, 900, saved.WindowSeconds)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierBalanceAlertRepositoryUpsertConfigWritesNullableOverrides(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	now := time.Now()
	repo := &supplierBalanceAlertRepository{db: db}

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO supplier_balance_alert_configs`)).
		WithArgs(int64(7), true, "10", 3600, nil, nil, nil, nil).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`(?s)FROM supplier_providers p\s+LEFT JOIN supplier_balance_alert_configs c ON c\.provider_id = p\.id\s+LEFT JOIN supplier_balance_depletion_settings g ON g\.id = 1\s+WHERE p\.deleted_at IS NULL\s+AND p\.id = \$1`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "provider_id", "provider_code", "provider_name", "provider_type", "provider_enabled",
			"enabled", "threshold", "cooldown_seconds", "last_scan_at", "last_balance", "last_scan_status",
			"last_scan_error", "created_at", "updated_at",
			"global_enabled", "global_window_seconds", "global_depletion_minutes", "global_min_drop",
			"depletion_enabled", "depletion_window_seconds", "depletion_minutes", "depletion_min_drop",
		}).AddRow(
			int64(1), int64(7), "p", "Provider", "custom", true,
			true, "10", 3600, nil, nil, "never", "", now, now,
			true, 600, 15, "2",
			nil, nil, nil, nil,
		))
	config, err := repo.UpsertConfig(context.Background(), 7, service.SupplierBalanceAlertConfigInput{
		Enabled: true, Threshold: "10", CooldownSeconds: 3600,
	})
	require.NoError(t, err)
	require.True(t, config.DepletionEnabled)
	require.Equal(t, 600, config.DepletionWindowSeconds)
	require.Equal(t, 15, config.DepletionMinutes)
	require.Equal(t, "2", config.DepletionMinDrop.String())
	require.Nil(t, config.DepletionEnabledOverride)
	require.NoError(t, mock.ExpectationsWereMet())
}
