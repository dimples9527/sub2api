package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierGroupHealthTimelineMigration 钉住 255 建的分组健康时刻表。
//
// 这张表是「历史定格」的落点：写入时把分组、账号名、状态、耗时按当时的事实落库，
// 读取侧只做聚合，不再按当前调度状态或当前分组关系重算。因此：
//   - 主键必须是 (group_id, bucket_at, account_id)，同一桶同一账号只留一行，写入可幂等 upsert；
//   - 不能建外键，分组/账号被删改名后历史仍要可读；
//   - 需要 bucket_at 单列索引，保留期清理是按时间范围删，不经过 group_id 前缀。
func TestSupplierGroupHealthTimelineMigration(t *testing.T) {
	content, err := FS.ReadFile("255_supplier_group_health_timeline.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS supplier_group_health_timeline")
	require.Contains(t, sql, "PRIMARY KEY (group_id, bucket_at, account_id)")
	require.Contains(t, sql, "CREATE INDEX IF NOT EXISTS idx_supplier_group_health_timeline_bucket_at")
	// 状态取值受限，避免写入未知状态把聚合口径搅乱。
	require.Contains(t, sql, "CHECK (status IN ('healthy', 'slow', 'failed', 'unavailable'))")
	// 不建外键：删除/改名分组或账号后，历史语义仍要保留。
	require.NotContains(t, sql, "FOREIGN KEY")
	require.NotContains(t, sql, "REFERENCES")
	// 这张表只放聚合所需的健康事实，不得成为存放凭据的地方（沿用 249 的安全口径）。
	require.NotContains(t, sql, "api_key")
}
