package monitoring

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/notifyx"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

// notify_dispatch.go 是告警通知发送编排（api-monitoring.md v1.5 §2.3 / D-16）：
// 告警引擎产生 open / close 事件 → 入进程内队列 → 发送协程串行消费（不阻塞采样
// 与告警判定）→ 对每个启用渠道（rule_ids 为空或含该规则；close 另需 notify_recover）
// 最多尝试 3 次（间隔 5s / 30s，单次超时 10s）→ 追加一条 monitoring_notify_log
// （I-12：每个「事件 × 渠道」至多一条记录，重试在记录落库前完成）。
// 失败只进记录、不影响告警、不自动补发；面板重启时队列中未发送的事件丢弃。

// notifyJob 是队列中的一条待发送事件（open → alert；close → recover）。
type notifyJob struct {
	Kind        string // alert | recover
	RuleID      int64
	RuleLabel   string
	Metric      string
	Value       float64
	Threshold   float64
	At          time.Time
	Message     string
	DurationMin int
}

// onAlertEvents 告警引擎事件回调（EvaluateAlerts 锁外调用）：规则修改 / 停用 /
// 删除导致的关闭（Silent）不发恢复通知；其余事件非阻塞入队（队列满丢弃并记日志）。
func (s *Service) onAlertEvents(events []emittedEvent) {
	if s.notifyChannels == nil || s.notifier == nil {
		return
	}
	for _, ev := range events {
		if ev.Silent {
			continue
		}
		kind := notifyKindAlert
		if ev.Event.Kind == eventClose {
			kind = notifyKindRecover
		}
		at := time.Now().UTC()
		if t, err := time.Parse(time.RFC3339, ev.Event.At); err == nil {
			at = t.UTC()
		}
		job := notifyJob{
			Kind: kind, RuleID: ev.RuleID, RuleLabel: ruleLabel(ev.Metric, ev.Threshold, ev.DurationMin),
			Metric: ev.Metric, Value: ev.Event.Value, Threshold: ev.Threshold, At: at,
			Message: ev.Event.Message, DurationMin: ev.DurationMin,
		}
		select {
		case s.notifyQ <- job:
		default:
			slog.Warn("monitoring: notify queue full, alert event dropped",
				"ruleId", ev.RuleID, "kind", kind)
		}
	}
}

// RunNotifyDispatcher 发送协程（单写者串行消费；ctx 取消返回 nil，未发送事件丢弃）。
func (s *Service) RunNotifyDispatcher(ctx context.Context) error {
	if s.notifyChannels == nil {
		return nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case job := <-s.notifyQ:
			s.processNotifyJob(ctx, job)
		}
	}
}

// processNotifyJob 事件路由与逐渠道投递（失败不影响其他渠道）。
func (s *Service) processNotifyJob(ctx context.Context, job notifyJob) {
	channels, err := s.notifyChannels.List(ctx)
	if err != nil {
		slog.WarnContext(ctx, "monitoring: list notify channels for dispatch", "err", err)
		return
	}
	hostname := hostnameOf()
	for _, ch := range channels {
		if ctx.Err() != nil {
			return
		}
		if !ch.Enabled {
			continue // 停用渠道不参与发送路由
		}
		if len(ch.RuleIDs) > 0 && !containsInt64(ch.RuleIDs, job.RuleID) {
			continue // rule_ids 为空=全部规则（I-10）；非空=仅绑定规则
		}
		if job.Kind == notifyKindRecover && !ch.NotifyRecover {
			continue // close 事件仅当 notifyRecover=true 才投递
		}
		s.deliverNotifyJob(ctx, ch, job, hostname)
	}
}

// deliverNotifyJob 单「事件 × 渠道」投递：最多 3 次尝试（间隔 5s / 30s，单次超时
// 10s），成功即停；完成后追加一条发送记录（attempts=实际尝试次数）。
func (s *Service) deliverNotifyJob(ctx context.Context, ch storemon.NotifyChannel, job notifyJob, hostname string) {
	start := time.Now()
	msg := renderNotifyMessage(job, hostname, start)
	resolved, rerr := s.resolveChannel(ch)
	attempts := 0
	var httpStatus int
	var lastErr error
	if rerr != nil {
		// 机密无法读取（密钥缺失 / 损坏 / 无机密）：按 1 次失败尝试如实记录。
		attempts = 1
		lastErr = rerr
	} else {
		maxAttempts := 1 + len(s.notifyRetry)
		for i := 0; i < maxAttempts; i++ {
			if i > 0 {
				delay := s.notifyRetry[i-1]
				timer := time.NewTimer(delay)
				select {
				case <-ctx.Done():
					timer.Stop()
					return // 面板退出：未完成事件丢弃，不写记录
				case <-timer.C:
				}
			}
			attempts++
			actx, cancel := context.WithTimeout(ctx, s.notifyTimeoutOr())
			httpStatus, lastErr = s.notifier.Send(actx, resolved, msg)
			cancel()
			if lastErr == nil {
				break
			}
		}
	}
	duration := time.Since(start).Milliseconds()
	if duration < 0 {
		duration = 0
	}
	var statusPtr *int64
	if httpStatus > 0 {
		st := int64(httpStatus)
		statusPtr = &st
	}
	var errPtr *string
	if lastErr != nil {
		es := clip(lastErr.Error(), 200)
		errPtr = &es
	}
	ruleID := job.RuleID
	label := job.RuleLabel
	s.recordNotifyLog(ctx, storemon.NotifyLog{
		Kind: job.Kind, ChannelID: ch.ID, ChannelName: ch.Name, ChannelType: ch.Type,
		RuleID: &ruleID, RuleLabel: &label, Status: notifyStatusOf(lastErr == nil), Attempts: attempts,
		HTTPStatus: statusPtr, ErrorSummary: errPtr, DurationMs: duration, CreatedAt: s.nowTime(),
	})
}

// ruleLabel 规则显示名（如「CPU 使用率超过 90%，持续 5 分钟」；发送记录与消息正文用）。
func ruleLabel(metric string, threshold float64, duration int) string {
	ts := strconv.FormatFloat(threshold, 'f', -1, 64)
	switch metric {
	case metricCPU:
		return fmt.Sprintf("CPU 使用率超过 %s%%，持续 %d 分钟", ts, duration)
	case metricMem:
		return fmt.Sprintf("内存使用率超过 %s%%，持续 %d 分钟", ts, duration)
	case metricDisk:
		return fmt.Sprintf("磁盘使用率超过 %s%%，持续 %d 分钟", ts, duration)
	case metricLoad:
		return fmt.Sprintf("1 分钟负载超过 %s，持续 %d 分钟", ts, duration)
	}
	return fmt.Sprintf("%s 超过 %s，持续 %d 分钟", metric, ts, duration)
}

// metricUnit 指标展示单位（消息正文用）。
func metricUnit(metric string) string {
	switch metric {
	case metricCPU, metricMem, metricDisk:
		return "%"
	case metricLoad:
		return ""
	}
	return ""
}

func formatMetricValue(metric string, v float64) string {
	if metricUnit(metric) == "%" {
		return strconv.FormatFloat(v, 'f', 1, 64) + "%"
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// renderNotifyMessage 内置文本模板（D-16：告警=规则名 / 指标当前值与阈值 / 已持续
// 时长 / 主机名 / 时间；恢复=规则名 / 恢复时间 / 持续了多久；测试=固定文本）。
func renderNotifyMessage(job notifyJob, hostname string, at time.Time) notifyx.Message {
	ts := at.UTC().Format(time.RFC3339)
	var subject, text string
	switch job.Kind {
	case notifyKindRecover:
		subject = "【斗拱面板】恢复：" + job.RuleLabel
		text = fmt.Sprintf("【告警恢复】\n规则：%s\n指标当前值：%s（阈值 %s）\n恢复时间：%s\n主机：%s\n说明：%s",
			job.RuleLabel, formatMetricValue(job.Metric, job.Value), formatMetricValue(job.Metric, job.Threshold),
			ts, hostname, job.Message)
	default:
		subject = "【斗拱面板】告警：" + job.RuleLabel
		text = fmt.Sprintf("【告警】\n规则：%s\n指标当前值：%s（阈值 %s）\n已持续：至少 %d 分钟\n时间：%s\n主机：%s\n说明：%s",
			job.RuleLabel, formatMetricValue(job.Metric, job.Value), formatMetricValue(job.Metric, job.Threshold),
			job.DurationMin, ts, hostname, job.Message)
	}
	return notifyx.Message{
		Kind: job.Kind, Subject: subject, RuleLabel: job.RuleLabel, Metric: job.Metric,
		Hostname: hostname, At: at.UTC(), Value: job.Value, Threshold: job.Threshold, Text: text,
	}
}

func testNotifySubject() string { return "【斗拱面板】测试通知" }

func testNotifyText(hostname string, at time.Time) string {
	return fmt.Sprintf("这是一条来自斗拱面板的测试通知，收到即表示该通知渠道配置可用。\n主机：%s\n时间：%s",
		hostname, at.UTC().Format(time.RFC3339))
}

func containsInt64(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
