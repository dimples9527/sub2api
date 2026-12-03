package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

// GetBatchGroupOutputTPS 批量返回多个分组在时间窗口内的输出 TPS 统计。
//
// 只做转发与错误包装，样本过滤与最大值门槛由仓储层统一实现，
// 避免调用方各自拼 SQL 造成口径漂移。
func (s *UsageService) GetBatchGroupOutputTPS(
	ctx context.Context,
	groupIDs []int64,
	startTime, endTime time.Time,
) (map[int64]*usagestats.BatchGroupOutputTPS, error) {
	stats, err := s.usageRepo.GetBatchGroupOutputTPS(ctx, groupIDs, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("get batch group output tps: %w", err)
	}
	return stats, nil
}
