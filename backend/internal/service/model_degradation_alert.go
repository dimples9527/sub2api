package service

import (
	"context"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"go.uber.org/zap"
)

// 连续失败告警的冷却时长：同一配置在冷却期内只发一次「连续失败」通知。
const modelDegradationAlertCooldown = 12 * time.Hour

// ModelDegradationAlert 定时鹈鹕测试的异常告警内容。
type ModelDegradationAlert struct {
	RoundID        int64
	ScheduleID     int64
	GroupID        int64
	GroupName      string
	TriggerType    string
	Status         string
	TotalModels    int
	SuccessModels  int
	FailedModels   int
	FailedModelIDs []string
	ErrorCategory  string
	ErrorMessage   string
	OccurredAt     time.Time
}

// ModelDegradationAlertNotifier 发送异常告警；默认复用供应商通知渠道，单测可替换为桩。
type ModelDegradationAlertNotifier interface {
	Notify(ctx context.Context, alert ModelDegradationAlert) error
}

// supplierChannelAlertNotifier 把定时鹈鹕告警适配到供应商通知渠道的派发器。
//
// 告警作为分组维度事件 event_type=model_degradation_alert 写入渠道投递队列，
// 由现有供应商通知调度器完成发送、失败重试与投递记录展示；只投递给订阅了该事件的渠道。
type supplierChannelAlertNotifier struct {
	dispatcher SupplierModelDegradationAlertNotifier
}

func newSupplierChannelAlertNotifier(dispatcher SupplierModelDegradationAlertNotifier) ModelDegradationAlertNotifier {
	if dispatcher == nil {
		return nil
	}
	return &supplierChannelAlertNotifier{dispatcher: dispatcher}
}

func (n *supplierChannelAlertNotifier) Notify(ctx context.Context, alert ModelDegradationAlert) error {
	if n == nil || n.dispatcher == nil {
		return nil
	}
	return n.dispatcher.DispatchModelDegradationAlert(ctx, SupplierModelDegradationAlertEvent{
		ScheduleID:      alert.ScheduleID,
		RoundID:         alert.RoundID,
		GroupID:         alert.GroupID,
		GroupName:       alert.GroupName,
		TriggerType:     alert.TriggerType,
		RoundStatus:     alert.Status,
		TotalModels:     alert.TotalModels,
		SuccessModels:   alert.SuccessModels,
		FailedModels:    alert.FailedModels,
		FailedModelIDs:  alert.FailedModelIDs,
		FailureCategory: alert.ErrorCategory,
		FailureMessage:  alert.ErrorMessage,
		ObservedAt:      alert.OccurredAt,
	})
}

// NotifyFinishedRounds 扫描已完结但尚未处理告警的失败批次：
//   - 配置未就绪批次：必报（复用降噪保证同一配置问题只建一批）；
//   - 整轮全部失败：必报；
//   - 部分失败：仅当上一轮也存在失败模型时作为「连续失败」报，并带 12 小时冷却。
//
// 无论是否实际投出，处理后都会打上 notified_at 标记，避免每分钟重复扫描；
// 只有真正派发成功（含已写入渠道投递队列）才记录 alerted_at 供冷却判断。
func (s *ModelDegradationScheduleService) NotifyFinishedRounds(ctx context.Context) error {
	if s == nil || s.repo == nil {
		return nil
	}
	rounds, err := s.repo.ListUnnotifiedModelDegradationRounds(ctx, 50)
	if err != nil {
		return err
	}
	now := s.now()
	for i := range rounds {
		round := &rounds[i]
		shouldAlert := false
		switch {
		case strings.HasPrefix(round.ErrorCategory, "config_"):
			shouldAlert = true
		case round.Status == ModelDegradationRoundStatusFailed:
			shouldAlert = true
		case round.Status == ModelDegradationRoundStatusPartialFailed:
			previousFailed, prevErr := s.repo.PreviousRoundHadFailures(ctx, round)
			if prevErr != nil {
				logger.FromContext(ctx).Warn("model_degradation.alert_previous_round_failed",
					zap.Error(prevErr), zap.Int64("round_id", round.ID))
			} else if previousFailed {
				recent, recentErr := s.repo.HasRecentModelDegradationRoundAlert(ctx, round.ScheduleID, now.Add(-modelDegradationAlertCooldown))
				if recentErr != nil {
					logger.FromContext(ctx).Warn("model_degradation.alert_cooldown_check_failed",
						zap.Error(recentErr), zap.Int64("schedule_id", round.ScheduleID))
				} else if !recent {
					shouldAlert = true
				}
			}
		}

		alertSent := false
		if shouldAlert && s.notifier != nil {
			alert := ModelDegradationAlert{
				RoundID:       round.ID,
				ScheduleID:    round.ScheduleID,
				GroupID:       round.GroupID,
				GroupName:     round.GroupName,
				TriggerType:   round.TriggerType,
				Status:        round.Status,
				TotalModels:   round.TotalModels,
				SuccessModels: round.SuccessModels,
				FailedModels:  round.FailedModels,
				ErrorCategory: round.ErrorCategory,
				ErrorMessage:  round.ErrorMessage,
				OccurredAt:    round.LastAttemptAt,
			}
			if runs, listErr := s.repo.ListModelDegradationRoundRuns(ctx, round.ID, "", ""); listErr == nil {
				for j := range runs {
					if isModelDegradationFailedRun(&runs[j]) && strings.TrimSpace(runs[j].ModelID) != "" {
						alert.FailedModelIDs = append(alert.FailedModelIDs, runs[j].ModelID)
					}
				}
			}
			if notifyErr := s.notifier.Notify(ctx, alert); notifyErr != nil {
				logger.FromContext(ctx).Warn("model_degradation.alert_notify_failed",
					zap.Error(notifyErr), zap.Int64("round_id", round.ID))
			} else {
				alertSent = true
			}
		}
		if markErr := s.repo.MarkModelDegradationRoundNotified(ctx, round.ID, now, alertSent); markErr != nil {
			logger.FromContext(ctx).Warn("model_degradation.alert_mark_notified_failed",
				zap.Error(markErr), zap.Int64("round_id", round.ID))
		}
	}
	return nil
}
