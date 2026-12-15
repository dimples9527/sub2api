package service

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/robfig/cron/v3"
)

const (
	modelDegradationSchedulerStopTimeout = 3 * time.Second
	modelDegradationSchedulerRunTimeout  = 5 * time.Minute
)

// ModelDegradationScheduler 每分钟扫描到点的定时鹈鹕测试配置并触发执行。
//
// 多实例防重不靠进程内锁：RunDue 抢占每个配置时用数据库条件更新
// （enabled AND next_run_at <= now）推进 next_run_at，只有一个实例能抢到本轮。
type ModelDegradationScheduler struct {
	svc     *ModelDegradationScheduleService
	mu      sync.Mutex
	cron    *cron.Cron
	started bool
	stopped bool
	running atomic.Bool
}

// NewModelDegradationScheduler 创建定时鹈鹕测试调度器。
func NewModelDegradationScheduler(svc *ModelDegradationScheduleService) *ModelDegradationScheduler {
	return &ModelDegradationScheduler{svc: svc}
}

// Start 启动每分钟一次的扫描任务（幂等）。
func (s *ModelDegradationScheduler) Start() {
	if s == nil || s.svc == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.stopped {
		return
	}
	s.started = true

	resyncCtx, cancel := context.WithTimeout(context.Background(), modelDegradationSchedulerRunTimeout)
	if err := s.svc.ResyncSchedules(resyncCtx); err != nil {
		logger.LegacyPrintf("service.model_degradation_scheduler", "[ModelDegradationScheduler] resync schedules failed: %v", err)
	}
	cancel()

	c := cron.New(
		cron.WithParser(modelDegradationScheduleCronParser),
		cron.WithLocation(modelDegradationScheduleLocation),
	)
	if _, err := c.AddFunc("* * * * *", s.runDue); err != nil {
		logger.LegacyPrintf("service.model_degradation_scheduler", "[ModelDegradationScheduler] not started: %v", err)
		return
	}
	s.cron = c
	s.cron.Start()
	logger.LegacyPrintf("service.model_degradation_scheduler", "[ModelDegradationScheduler] started (tick=every minute)")
}

// Stop 优雅关闭调度器（幂等）。
func (s *ModelDegradationScheduler) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	s.stopped = true
	if s.cron == nil {
		return
	}
	ctx := s.cron.Stop()
	select {
	case <-ctx.Done():
	case <-time.After(modelDegradationSchedulerStopTimeout):
		logger.LegacyPrintf("service.model_degradation_scheduler", "[ModelDegradationScheduler] cron stop timed out")
	}
	s.cron = nil
}

// runDue 是每分钟触发的扫描入口；上一轮扫描未结束时直接跳过，避免堆积。
func (s *ModelDegradationScheduler) runDue() {
	if s == nil || s.svc == nil {
		return
	}
	if !s.running.CompareAndSwap(false, true) {
		return
	}
	defer s.running.Store(false)

	ctx, cancel := context.WithTimeout(context.Background(), modelDegradationSchedulerRunTimeout)
	defer cancel()
	if err := s.svc.RunDue(ctx, time.Now()); err != nil {
		logger.LegacyPrintf("service.model_degradation_scheduler", "[ModelDegradationScheduler] run due failed: %v", err)
	}
}
