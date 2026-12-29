package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSupplierProviderGroupsPlatformMigrationAddsPlatformColumn(t *testing.T) {
	content, err := FS.ReadFile("284_supplier_provider_groups_platform.sql")
	require.NoError(t, err)

	sqlText := string(content)
	require.Contains(t, sqlText, "ALTER TABLE supplier_provider_groups")
	require.Contains(t, sqlText, "ADD COLUMN IF NOT EXISTS platform VARCHAR(64) NOT NULL DEFAULT ''")
	require.Contains(t, sqlText, "idx_supplier_provider_groups_platform")
}
