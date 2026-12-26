package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

const (
	maxAlertRules = 20
	alertEventCap = 200
	metricCPU     = "cpu"
	metricMem     = "mem"
	metricDisk    = "disk"
	metricLoad    = "load"
	eventOpen     = "open"
	eventClose    = "close"
)

// AlertRuleStore 告警规则持久化（store/monitoring.AlertRepo 实现）。
type AlertRuleStore interface {
	ListAlertRules(ctx context.Context) ([]storemon.AlertRule, error)
	InsertAlertRule(ctx context.Context, metric string, threshold float64, durationMin int, enabled bool) (storemon.AlertRule, error)
	UpdateAlertRule(ctx context.Context, id int64, metric string, threshold float64, durationMin int, enabled bool) error
	DeleteAlertRule(ctx context.Context, id int64) error
}

// AlertRuleBody 是规则增改的请求体。enabled 省略时按启用处理。
type AlertRuleBody struct {
	ID              int64    `json:"id"`
	Metric          string   `json:"metric"`
	Threshold       *float64 `json:"threshold"`
	DurationMinutes *float64 `json:"durationMinutes"`
	Enabled         *bool    `json:"enabled"`
}

// AlertRuleData 是规则的响应条目。
type AlertRuleData struct {
	ID              int64   `json:"id"`
	Metric          string  `json:"metric"`
	Threshold       float64 `json:"threshold"`
	DurationMinutes int     `json:"durationMinutes"`
	Enabled         bool    `json:"enabled"`
	UpdatedAt       string  `json:"updatedAt"`
}

// AlertRuleList 是 GET /monitoring/alert/rules 的 data。
type AlertRuleList struct {
	Rules []AlertRuleData `json:"rules"`
}

// ActiveAlert 是当前仍在触发的告警。
type ActiveAlert struct {
	RuleID          int64   `json:"ruleId"`
	Metric          string  `json:"metric"`
	Threshold       float64 `json:"threshold"`
	DurationMinutes int     `json:"durationMinutes"`
	Value           float64 `json:"value"`
	Mount           string  `json:"mount,omitempty"`
	Since           string  `json:"since"`
	Message         string  `json:"message"`
}

// AlertEvent 是内存环形里的一条触发或恢复记录。
type AlertEvent struct {
	ID        int64   `json:"id"`
	RuleID    int64   `json:"ruleId"`
	Metric    string  `json:"metric"`
	Kind      string  `json:"kind"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	At        string  `json:"at"`
	Message   string  `json:"message"`
}

// AlertsData 是 GET /monitoring/alerts 的 data。events 最新在前，最多 200 条。
type AlertsData struct {
	Active []ActiveAlert `json:"active"`
	Events []AlertEvent  `json:"events"`
}

type alertTrack struct {
	metric      string
	threshold   float64
	duration    int
	breachSince time.Time
	breaching   bool
	firing      bool
	value       float64
	mount       string
	lastTS      time.Time
}

type alertEngine struct {
	mu     sync.Mutex
	tracks map[int64]*alertTrack
	events []AlertEvent
	nextID int64
	// onEvent 事件回调（锁外调用；v1.5：告警通知发送编排的驱动入口，D-16）。
	onEvent func(events []emittedEvent)
}

// emittedEvent 是一次告警判定产出的新事件（带规则快照与是否静默标记）。
// Silent=true：规则被修改 / 停用 / 删除导致的关闭——不触发恢复通知（D-16）。
type emittedEvent struct {
	Event       AlertEvent
	RuleID      int64
	Metric      string
	Threshold   float64 // 判定时的规则快照（通知正文渲染用）
	DurationMin int
	Silent      bool
}

func newAlertEngine() *alertEngine {
	return &alertEngine{tracks: map[int64]*alertTrack{}}
}

// attachAlertStore 在 PrefRepo 上接规则仓库和同库审计。其它 PrefStore 实现保持只读布局。
func (s *Service) attachAlertStore(prefs PrefStore) {
	binder, ok := prefs.(interface {
		AlertRepo() *storemon.AlertRepo
		SharedDB() *sql.DB
	})
	if !ok || binder == nil {
		return
	}
	if repo := binder.AlertRepo(); repo != nil {
		s.rules = repo
	}
	if db := binder.SharedDB(); db != nil {
		s.audit = audit.New(storeauth.NewAuditRepo(db), time.Now)
		// v1.5：历史落库（迁移 037）与通知渠道 / 发送记录（迁移 038）仓储同源自同一连接。
		s.history = storemon.NewHistoryRepo(db)
		s.notifyChannels = storemon.NewNotifyChannelRepo(db)
		s.notifyLogs = storemon.NewNotifyLogRepo(db)
	}
}

// EvaluateAlerts 用本轮采样判定已启用的规则。由采集 tick 调用，不另起 goroutine。
// 指标缺失时不推进、也不清除持续计时。规则仓库未装配时直接返回。
func (s *Service) EvaluateAlerts(ctx context.Context, sample Sample) {
	if s == nil || s.rules == nil || s.engine == nil {
		return
	}
	rules, err := s.rules.ListAlertRules(ctx)
	if err != nil {
		slog.WarnContext(ctx, "monitoring: list alert rules", "err", err)
		return
	}
	events := s.engine.apply(sample, rules)
	if len(events) > 0 && s.engine.onEvent != nil {
		s.engine.onEvent(events) // 锁外回调：入通知队列（不阻塞采样与告警判定，D-16）
	}
}

// Alerts 返回当前告警与内存事件（不读库）。
func (s *Service) Alerts() AlertsData {
	if s == nil || s.engine == nil {
		return AlertsData{Active: []ActiveAlert{}, Events: []AlertEvent{}}
	}
	return s.engine.snapshot()
}

// ListAlertRules 返回全部规则（两角色可看）。
func (s *Service) ListAlertRules(ctx context.Context) (*AlertRuleList, error) {
	if s.rules == nil {
		return nil, errcode.ErrInternal
	}
	rows, err := s.rules.ListAlertRules(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]AlertRuleData, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAlertRuleData(row))
	}
	return &AlertRuleList{Rules: out}, nil
}

// CreateAlertRule 新增规则（管理员）。条数上限 20。
func (s *Service) CreateAlertRule(ctx context.Context, actor *authsvc.Identity, body AlertRuleBody) (*AlertRuleData, error) {
	if s.rules == nil {
		return nil, errcode.ErrInternal
	}
	metric, threshold, minutes, enabled, verr := validateRule(body, false)
	if verr != nil {
		return nil, verr
	}
	rows, err := s.rules.ListAlertRules(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) >= maxAlertRules {
		return nil, errcode.ErrMonitoringRuleLimit
	}
	row, err := s.rules.InsertAlertRule(ctx, metric, threshold, minutes, enabled)
	if err != nil {
		return nil, err
	}
	s.writeAudit(ctx, actor, auditActionRuleCreate, auditObjectRule, itoa(row.ID), audit.ResultSuccess, ruleDetail(row))
	s.EvaluateAlerts(ctx, s.latestSample())
	data := toAlertRuleData(row)
	return &data, nil
}

// UpdateAlertRule 覆盖一条规则（管理员）。
func (s *Service) UpdateAlertRule(ctx context.Context, actor *authsvc.Identity, body AlertRuleBody) (*AlertRuleData, error) {
	if s.rules == nil {
		return nil, errcode.ErrInternal
	}
	metric, threshold, minutes, enabled, verr := validateRule(body, true)
	if verr != nil {
		return nil, verr
	}
	if err := s.rules.UpdateAlertRule(ctx, body.ID, metric, threshold, minutes, enabled); err != nil {
		if errors.Is(err, storemon.ErrAlertRuleNotFound) {
			return nil, errcode.ErrMonitoringRuleNotFound
		}
		return nil, err
	}
	row := storemon.AlertRule{
		ID: body.ID, Metric: metric, Threshold: threshold, DurationMin: minutes, Enabled: enabled,
		UpdatedAt: time.Now().UTC(),
	}
	s.writeAudit(ctx, actor, auditActionRuleUpdate, auditObjectRule, itoa(body.ID), audit.ResultSuccess, ruleDetail(row))
	s.EvaluateAlerts(ctx, s.latestSample())
	fresh, err := s.findRule(ctx, body.ID)
	if err != nil {
		data := toAlertRuleData(row)
		return &data, nil
	}
	return fresh, nil
}

// DeleteAlertRule 删除一条规则（管理员）。
func (s *Service) DeleteAlertRule(ctx context.Context, actor *authsvc.Identity, id int64) error {
	if s.rules == nil {
		return errcode.ErrInternal
	}
	if id <= 0 {
		return errcode.ErrValidation.WithFields(errcode.Field("id", "请指定规则", "Rule must be specified"))
	}
	// I-10（规则删除编排，2.3）：删除规则行并从所有渠道 rule_ids 移除该标识（同事务，
	// 不阻断删除）；仓库未提供同事务实现时回落单删（渠道绑定残留由后续校验兜底）。
	var delErr error
	if unbinder, ok := s.rules.(interface {
		DeleteAlertRuleAndUnbindChannels(ctx context.Context, id int64) error
	}); ok {
		delErr = unbinder.DeleteAlertRuleAndUnbindChannels(ctx, id)
	} else {
		delErr = s.rules.DeleteAlertRule(ctx, id)
	}
	if delErr != nil {
		if errors.Is(delErr, storemon.ErrAlertRuleNotFound) {
			return errcode.ErrMonitoringRuleNotFound
		}
		return delErr
	}
	s.writeAudit(ctx, actor, auditActionRuleDelete, auditObjectRule, itoa(id), audit.ResultSuccess, map[string]any{"id": id})
	s.EvaluateAlerts(ctx, s.latestSample())
	return nil
}

func (s *Service) findRule(ctx context.Context, id int64) (*AlertRuleData, error) {
	rows, err := s.rules.ListAlertRules(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.ID == id {
			data := toAlertRuleData(row)
			return &data, nil
		}
	}
	return nil, errcode.ErrMonitoringRuleNotFound
}

func (s *Service) latestSample() Sample {
	if s.buf == nil {
		return Sample{}
	}
	smp, ok := s.buf.Latest()
	if !ok {
		return Sample{}
	}
	return smp
}

func toAlertRuleData(row storemon.AlertRule) AlertRuleData {
	return AlertRuleData{
		ID:              row.ID,
		Metric:          row.Metric,
		Threshold:       row.Threshold,
		DurationMinutes: row.DurationMin,
		Enabled:         row.Enabled,
		UpdatedAt:       row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func ruleDetail(row storemon.AlertRule) map[string]any {
	return map[string]any{
		"id":              row.ID,
		"metric":          row.Metric,
		"threshold":       row.Threshold,
		"durationMinutes": row.DurationMin,
		"enabled":         row.Enabled,
	}
}

func validateRule(body AlertRuleBody, needID bool) (metric string, threshold float64, minutes int, enabled bool, err error) {
	var fields []errcode.FieldError
	if needID && body.ID <= 0 {
		fields = append(fields, errcode.Field("id", "请指定规则", "Rule must be specified"))
	}
	metric = strings.TrimSpace(body.Metric)
	switch metric {
	case metricCPU, metricMem, metricDisk, metricLoad:
	default:
		fields = append(fields, errcode.Field("metric", "指标只能是 cpu、mem、disk、load",
			"Metric must be one of cpu, mem, disk, load"))
	}
	if body.Threshold == nil || math.IsNaN(*body.Threshold) || math.IsInf(*body.Threshold, 0) {
		fields = append(fields, errcode.Field("threshold", "请填写阈值", "Threshold is required"))
	} else {
		threshold = *body.Threshold
		switch metric {
		case metricCPU, metricMem, metricDisk:
			if threshold <= 0 || threshold > 100 {
				fields = append(fields, errcode.Field("threshold", "百分比阈值须大于 0 且不超过 100",
					"Percentage threshold must be greater than 0 and at most 100"))
			}
		case metricLoad:
			if threshold <= 0 || threshold > 10000 {
				fields = append(fields, errcode.Field("threshold", "负载阈值须大于 0 且不超过 10000",
					"Load threshold must be greater than 0 and at most 10000"))
			}
		}
	}
	if body.DurationMinutes == nil {
		fields = append(fields, errcode.Field("durationMinutes", "请填写持续分钟数",
			"Duration in minutes is required"))
	} else {
		d := *body.DurationMinutes
		if math.IsNaN(d) || math.IsInf(d, 0) || d != math.Trunc(d) || d < 1 || d > 1440 {
			fields = append(fields, errcode.Field("durationMinutes", "持续分钟数须为 1 到 1440 的整数",
				"Duration minutes must be an integer between 1 and 1440"))
		} else {
			minutes = int(d)
		}
	}
	if body.Enabled == nil {
		enabled = true
	} else {
		enabled = *body.Enabled
	}
	if len(fields) > 0 {
		return "", 0, 0, false, errcode.ErrValidation.WithFields(fields...)
	}
	return metric, threshold, minutes, enabled, nil
}

func (e *alertEngine) apply(sample Sample, rules []storemon.AlertRule) []emittedEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []emittedEvent
	// emit 记录事件并收集通知驱动用的规则快照；silent=true 的关闭（规则修改 / 停用 /
	// 删除引起）不触发恢复通知（D-16）。
	emit := func(at time.Time, tr *alertTrack, ruleID int64, kind, message string, silent bool) {
		ev := e.push(at, tr, ruleID, kind, message)
		out = append(out, emittedEvent{
			Event: ev, RuleID: ruleID, Metric: tr.metric,
			Threshold: tr.threshold, DurationMin: tr.duration, Silent: silent,
		})
	}
	seen := make(map[int64]bool, len(rules))
	for _, rule := range rules {
		seen[rule.ID] = true
		tr := e.tracks[rule.ID]
		if tr == nil {
			tr = &alertTrack{}
			e.tracks[rule.ID] = tr
		}
		if tr.metric != rule.Metric || tr.threshold != rule.Threshold || tr.duration != rule.DurationMin {
			if tr.firing {
				emit(sample.TS, tr, rule.ID, eventClose, "规则已修改，告警解除", true)
			}
			tr.breaching = false
			tr.firing = false
			tr.metric = rule.Metric
			tr.threshold = rule.Threshold
			tr.duration = rule.DurationMin
		}
		if !rule.Enabled {
			if tr.firing {
				emit(sample.TS, tr, rule.ID, eventClose, "规则已停用，告警解除", true)
			}
			tr.firing = false
			tr.breaching = false
			continue
		}
		val, mount, ok := metricValue(sample, rule.Metric)
		if !ok {
			continue
		}
		tr.value = val
		tr.mount = mount
		tr.lastTS = sample.TS
		if val >= rule.Threshold {
			if !tr.breaching {
				tr.breaching = true
				tr.breachSince = sample.TS
			}
			need := tr.breachSince.Add(time.Duration(rule.DurationMin) * time.Minute)
			if !tr.firing && !sample.TS.Before(need) {
				tr.firing = true
				emit(sample.TS, tr, rule.ID, eventOpen, openMessage(tr, sample.TS), false)
			}
			continue
		}
		if tr.firing {
			emit(sample.TS, tr, rule.ID, eventClose, closeMessage(rule.Metric, tr.mount), false)
		}
		tr.firing = false
		tr.breaching = false
	}
	for id, tr := range e.tracks {
		if seen[id] {
			continue
		}
		if tr.firing {
			emit(sample.TS, tr, id, eventClose, "规则已删除，告警解除", true)
		}
		delete(e.tracks, id)
	}
	return out
}

func (e *alertEngine) push(at time.Time, tr *alertTrack, ruleID int64, kind, message string) AlertEvent {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	e.nextID++
	ev := AlertEvent{
		ID:        e.nextID,
		RuleID:    ruleID,
		Metric:    tr.metric,
		Kind:      kind,
		Value:     tr.value,
		Threshold: tr.threshold,
		At:        at.UTC().Format(time.RFC3339),
		Message:   message,
	}
	e.events = append(e.events, ev)
	if len(e.events) > alertEventCap {
		e.events = append([]AlertEvent(nil), e.events[len(e.events)-alertEventCap:]...)
	}
	return ev
}

func (e *alertEngine) snapshot() AlertsData {
	e.mu.Lock()
	defer e.mu.Unlock()
	active := make([]ActiveAlert, 0)
	ids := make([]int64, 0, len(e.tracks))
	for id := range e.tracks {
		ids = append(ids, id)
	}
	sortIDs(ids)
	for _, id := range ids {
		tr := e.tracks[id]
		if tr == nil || !tr.firing {
			continue
		}
		since := tr.breachSince
		if since.IsZero() {
			since = tr.lastTS
		}
		active = append(active, ActiveAlert{
			RuleID:          id,
			Metric:          tr.metric,
			Threshold:       tr.threshold,
			DurationMinutes: tr.duration,
			Value:           tr.value,
			Mount:           tr.mount,
			Since:           since.UTC().Format(time.RFC3339),
			Message:         openMessage(tr, tr.lastTS),
		})
	}
	events := make([]AlertEvent, len(e.events))
	for i := range e.events {
		events[len(events)-1-i] = e.events[i]
	}
	return AlertsData{Active: active, Events: events}
}

func sortIDs(ids []int64) {
	for i := 1; i < len(ids); i++ {
		j := i
		for j > 0 && ids[j] < ids[j-1] {
			ids[j], ids[j-1] = ids[j-1], ids[j]
			j--
		}
	}
}

func metricValue(sample Sample, metric string) (float64, string, bool) {
	switch metric {
	case metricCPU:
		if sample.CPUTotal == nil {
			return 0, "", false
		}
		return *sample.CPUTotal, "", true
	case metricMem:
		if sample.MemUsedPercent == nil {
			return 0, "", false
		}
		return *sample.MemUsedPercent, "", true
	case metricLoad:
		if sample.Load1 == nil {
			return 0, "", false
		}
		return *sample.Load1, "", true
	case metricDisk:
		return diskPeak(sample)
	default:
		return 0, "", false
	}
}

// diskPeak 取使用率最高的挂载点。没有可用容量时视为本轮缺失。
func diskPeak(sample Sample) (float64, string, bool) {
	if len(sample.DiskCapacity) == 0 {
		return 0, "", false
	}
	found := false
	var best float64
	var mount string
	for _, item := range sample.DiskCapacity {
		if item.TotalBytes == 0 {
			continue
		}
		pct := float64(item.UsedBytes) / float64(item.TotalBytes) * 100
		if !found || pct > best {
			found = true
			best = pct
			mount = item.Mount
		}
	}
	if !found {
		return 0, "", false
	}
	return round1(best), mount, true
}

func openMessage(tr *alertTrack, now time.Time) string {
	minutes := tr.duration
	if !tr.breachSince.IsZero() && !now.IsZero() {
		elapsed := int(now.Sub(tr.breachSince) / time.Minute)
		if elapsed > minutes {
			minutes = elapsed
		}
	}
	switch tr.metric {
	case metricCPU:
		return fmt.Sprintf("CPU 使用率 %.1f%% 已连续 %d 分钟超过 %.1f%%", tr.value, minutes, tr.threshold)
	case metricMem:
		return fmt.Sprintf("内存使用率 %.1f%% 已连续 %d 分钟超过 %.1f%%", tr.value, minutes, tr.threshold)
	case metricDisk:
		if tr.mount == "" {
			return fmt.Sprintf("磁盘使用率 %.1f%% 已连续 %d 分钟超过 %.1f%%", tr.value, minutes, tr.threshold)
		}
		return fmt.Sprintf("磁盘 %s 使用率 %.1f%% 已连续 %d 分钟超过 %.1f%%", tr.mount, tr.value, minutes, tr.threshold)
	case metricLoad:
		return fmt.Sprintf("1 分钟负载 %.2f 已连续 %d 分钟超过 %.2f", tr.value, minutes, tr.threshold)
	default:
		return "告警条件已满足"
	}
}

func closeMessage(metric, mount string) string {
	switch metric {
	case metricCPU:
		return "CPU 使用率已低于阈值，告警解除"
	case metricMem:
		return "内存使用率已低于阈值，告警解除"
	case metricDisk:
		if mount == "" {
			return "磁盘使用率已低于阈值，告警解除"
		}
		return fmt.Sprintf("磁盘 %s 使用率已低于阈值，告警解除", mount)
	case metricLoad:
		return "1 分钟负载已低于阈值，告警解除"
	default:
		return "告警解除"
	}
}
