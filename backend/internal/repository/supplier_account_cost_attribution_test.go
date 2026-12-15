package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestSupplierAccountCostAttributionReason(t *testing.T) {
	cases := []struct {
		name string
		row  service.SupplierAccountCostAttributionRow
		want string
	}{
		{
			name: "未绑定本地账号优先标记",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 0, UpstreamCost: 1, ExtraCost: 1},
			want: service.SupplierCostAttributionReasonUnbound,
		},
		{
			name: "无本地用量但有健康检查",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 1, Requests: 0, HealthTestCount: 158, ExtraCost: 1.38},
			want: service.SupplierCostAttributionReasonIdleHealth,
		},
		{
			name: "无本地用量且无健康检查",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 1, Requests: 0, HealthTestCount: 0, ExtraCost: 0.5},
			want: service.SupplierCostAttributionReasonIdleNoHealth,
		},
		{
			name: "有本地用量且额外花费伴随健康检查",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 1, Requests: 10, HealthTestCount: 20, ExtraCost: 0.2},
			want: service.SupplierCostAttributionReasonExtraHealth,
		},
		{
			name: "有本地用量且额外花费但无健康检查",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 1, Requests: 10, HealthTestCount: 0, ExtraCost: 0.2},
			want: service.SupplierCostAttributionReasonExtra,
		},
		{
			name: "正常且有健康检查",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 1, Requests: 10, HealthTestCount: 20, ExtraCost: -0.1},
			want: service.SupplierCostAttributionReasonNormalHealth,
		},
		{
			name: "完全正常",
			row:  service.SupplierAccountCostAttributionRow{LocalAccountID: 1, Requests: 10, HealthTestCount: 0, ExtraCost: 0},
			want: service.SupplierCostAttributionReasonNormal,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, supplierAccountCostAttributionReason(tc.row))
		})
	}
}
