package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/adapter/notifyx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

// notify.go 是告警通知渠道管理（api-monitoring.md v1.5 D-15 / §4.5）：渠道
// CRUD、按类型的字段矩阵校验（ChannelValidator，R-14 AUTH_012 逐字段）、机密
// 整体加密（AES-256-GCM，只写不回显 I-19）、测试消息（同步一次、写记录）、
// 发送记录分页检索（§4.6）。发送链路见 notify_dispatch.go。

const (
	auditActionNotifyCreate = "notify_channel_create"
	auditActionNotifyUpdate = "notify_channel_update"
	auditActionNotifyDelete = "notify_channel_delete"
	auditActionNotifyTest   = "notify_channel_test"
	auditObjectNotify       = "notify_channel"

	notifyChannelLimit  = 10
	notifyMaxNameLen    = 64
	notifyMaxRecipients = 20

	notifyMsgSecretUnreadable   = "机密无法读取，请重新填写"
	notifyMsgSecretUnreadableEn = "Secret cannot be read, please re-enter it"

	notifyKindAlert   = "alert"
	notifyKindRecover = "recover"
	notifyKindTest    = "test"
	notifyStatusOK    = "success"
	notifyStatusFail  = "failure"
)

// notifyChannelTypes 渠道类型枚举（notify_channel_type）。
var notifyChannelTypes = map[string]bool{
	"smtp": true, "webhook": true, "wecom": true, "dingtalk": true, "feishu": true, "telegram": true,
}

// notifyEncryptions SMTP 加密方式（encryption ∈ none/starttls/ssl/auto）。
var notifyEncryptions = map[string]bool{"none": true, "starttls": true, "ssl": true, "auto": true}

// smtpConfig 是 smtp 渠道非机密配置（存储与响应形态一致）。
type smtpConfig struct {
	Host       string   `json:"host"`
	Port       int      `json:"port"`
	Encryption string   `json:"encryption"`
	Username   string   `json:"username"`
	From       string   `json:"from"`
	Recipients []string `json:"recipients"`
}

// webhookConfig 是 webhook 渠道非机密配置。
type webhookConfig struct {
	URL    string `json:"url"`
	Method string `json:"method"`
}

// telegramConfig 是 telegram 渠道非机密配置。
type telegramConfig struct {
	ChatID string `json:"chatId"`
}

// channelSecret 是渠道机密 JSON 对象（整体 AES-256-GCM 加密后落库；按 type 取
// 用子集，既不回显也不进审计）。
type channelSecret struct {
	Password   string            `json:"password,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	WebhookURL string            `json:"webhookUrl,omitempty"`
	SignSecret string            `json:"signSecret,omitempty"`
	BotToken   string            `json:"botToken,omitempty"`
}

// NotifyChannelItem 是渠道清单 / 详情的响应条目（机密不可见，仅 secretSet）。
type NotifyChannelItem struct {
	ID            int64          `json:"id"`
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	Enabled       bool           `json:"enabled"`
	RuleIDs       []int64        `json:"ruleIds"`
	NotifyRecover bool           `json:"notifyRecover"`
	Config        map[string]any `json:"config"`
	SecretSet     bool           `json:"secretSet"`
	CreatedAt     string         `json:"createdAt"`
	UpdatedAt     string         `json:"updatedAt"`
}

// NotifyChannelListData 是 GET /monitoring/notify-channel/list 的 data。
type NotifyChannelListData struct {
	Items []NotifyChannelItem `json:"items"`
}

// NotifyChannelIDData 是创建成功的 data（{id}）。
type NotifyChannelIDData struct {
	ID int64 `json:"id"`
}

// NotifyChannelRef 是更新 / 删除成功的 data（{channelId}）。
type NotifyChannelRef struct {
	ChannelID int64 `json:"channelId"`
}

// NotifyChannelBody 是渠道创建 / 更新 / 删除 / 测试的请求体（按接口取用子集；
// update 的 type 不可改——请求体中的 type 被忽略）。
type NotifyChannelBody struct {
	ChannelID     int64                      `json:"channelId"`
	Name          string                     `json:"name"`
	Type          string                     `json:"type"`
	Enabled       *bool                      `json:"enabled"`
	RuleIDs       *[]int64                   `json:"ruleIds"`
	NotifyRecover *bool                      `json:"notifyRecover"`
	Config        map[string]json.RawMessage `json:"config"`
	Secret        map[string]json.RawMessage `json:"secret"`
}

// NotifyTestData 是 POST /monitoring/notify-channel/test 的 data。
type NotifyTestData struct {
	Success    bool    `json:"success"`
	DurationMs int64   `json:"durationMs"`
	HTTPStatus *int    `json:"httpStatus"`
	Error      *string `json:"error"`
}

// NotifyLogQuery 是 GET /monitoring/notify-log/list 的 query 绑定形态。
type NotifyLogQuery struct {
	ChannelID int64  `form:"channelId"`
	Status    string `form:"status"`
	Kind      string `form:"kind"`
	From      string `form:"from"`
	To        string `form:"to"`
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
}

// NotifyLogItem 是发送记录列表项（渠道 / 规则为写入时快照引用，I-11）。
type NotifyLogItem struct {
	ID             int64   `json:"id"`
	Kind           string  `json:"kind"`
	ChannelID      int64   `json:"channelId"`
	ChannelName    string  `json:"channelName"`
	ChannelType    string  `json:"channelType"`
	ChannelDeleted bool    `json:"channelDeleted"`
	RuleID         *int64  `json:"ruleId"`
	RuleLabel      *string `json:"ruleLabel"`
	Status         string  `json:"status"`
	Attempts       int     `json:"attempts"`
	HTTPStatus     *int64  `json:"httpStatus"`
	ErrorSummary   *string `json:"errorSummary"`
	DurationMs     int64   `json:"durationMs"`
	CreatedAt      string  `json:"createdAt"`
}

// NotifyLogListData 是 GET /monitoring/notify-log/list 的 data。
type NotifyLogListData struct {
	Items []NotifyLogItem `json:"items"`
	Total int64           `json:"total"`
}

// SetDataDir 设置面板数据目录（通知机密密钥文件 monitoring-notify.key 所在）。
func (s *Service) SetDataDir(dir string) {
	s.dataDir = dir
	s.vault = newNotifyVault(dir)
}

// SetNotifier 替换通知适配器（测试注入假实现）。
func (s *Service) SetNotifier(n notifyx.Notifier) {
	if n != nil {
		s.notifier = n
	}
}

func (s *Service) notifyVaultOrErr() (*notifyVault, error) {
	if s.vault == nil {
		s.vault = newNotifyVault(s.dataDir)
	}
	if s.vault.dir == "" {
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "notify vault directory is not configured"})
	}
	return s.vault, nil
}

// ListNotifyChannels GET /monitoring/notify-channel/list（两角色；机密不可见）。
func (s *Service) ListNotifyChannels(ctx context.Context) (*NotifyChannelListData, error) {
	if s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	rows, err := s.notifyChannels.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]NotifyChannelItem, 0, len(rows))
	for _, ch := range rows {
		items = append(items, notifyChannelItemOf(ch))
	}
	return &NotifyChannelListData{Items: items}, nil
}

// GetNotifyChannel GET /monitoring/notify-channel/detail（两角色；编辑回填用，机密
// 不回填——表单显示「已设置，留空则不修改」）。
func (s *Service) GetNotifyChannel(ctx context.Context, channelID int64) (*NotifyChannelItem, error) {
	if s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	if channelID <= 0 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("channelId",
			"channelId 须为正整数", "channelId must be a positive integer"))
	}
	ch, err := s.notifyChannels.GetByID(ctx, channelID)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, errcode.ErrNotifyChannelNotFound
	}
	item := notifyChannelItemOf(*ch)
	return &item, nil
}

func notifyChannelItemOf(ch storemon.NotifyChannel) NotifyChannelItem {
	cfg := map[string]any{}
	if ch.Config != "" {
		_ = json.Unmarshal([]byte(ch.Config), &cfg)
	}
	if cfg == nil {
		cfg = map[string]any{}
	}
	ids := ch.RuleIDs
	if ids == nil {
		ids = []int64{}
	}
	return NotifyChannelItem{
		ID: ch.ID, Name: ch.Name, Type: ch.Type, Enabled: ch.Enabled, RuleIDs: ids,
		NotifyRecover: ch.NotifyRecover, Config: cfg, SecretSet: len(ch.SecretCipher) > 0,
		CreatedAt: formatTS(ch.CreatedAt), UpdatedAt: formatTS(ch.UpdatedAt),
	}
}

// CreateNotifyChannel POST /monitoring/notify-channel/create（admin）：校验顺序
// name → type → 渠道数上限（MON_010）→ name 唯一（MON_011）→ ruleIds → config /
// secret 字段矩阵（I-18）；成功 {id} + 审计 notify_channel_create。
func (s *Service) CreateNotifyChannel(ctx context.Context, actor *authsvc.Identity, body NotifyChannelBody) (*NotifyChannelIDData, error) {
	if s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || utf8.RuneCountInString(name) > notifyMaxNameLen {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("name",
			"渠道名称不能为空且不超过 64 字符", "Channel name is required and must not exceed 64 characters"))
	}
	typ := strings.TrimSpace(body.Type)
	if !notifyChannelTypes[typ] {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("type",
			"渠道类型非法（smtp|webhook|wecom|dingtalk|feishu|telegram）",
			"Invalid channel type (smtp|webhook|wecom|dingtalk|feishu|telegram)"))
	}
	n, err := s.notifyChannels.Count(ctx)
	if err != nil {
		return nil, err
	}
	if n >= notifyChannelLimit {
		return nil, errcode.ErrNotifyChannelLimit
	}
	existing, err := s.notifyChannels.GetByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errcode.ErrNotifyChannelNameTaken
	}
	ruleIDs, rerr := s.validateRuleRefs(ctx, body.RuleIDs)
	if rerr != nil {
		return nil, rerr
	}
	cfgJSON, secJSON, fields := validateChannelFields(typ, body.Config, body.Secret, true)
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	vault, verr := s.notifyVaultOrErr()
	if verr != nil {
		return nil, verr
	}
	cipher, serr := vault.Seal([]byte(secJSON))
	if serr != nil {
		return nil, serr
	}
	ch := storemon.NotifyChannel{
		Name: name, Type: typ, Enabled: boolOr(body.Enabled, true), NotifyRecover: boolOr(body.NotifyRecover, true),
		RuleIDs: ruleIDs, Config: cfgJSON, SecretCipher: cipher,
	}
	id, err := s.notifyChannels.Create(ctx, ch, s.nowTime())
	if err != nil {
		if errors.Is(err, storemon.ErrNotifyChannelNameTaken) {
			return nil, errcode.ErrNotifyChannelNameTaken
		}
		return nil, err
	}
	s.writeAudit(ctx, actor, auditActionNotifyCreate, auditObjectNotify, itoa(id), audit.ResultSuccess,
		map[string]any{"id": id, "name": name, "type": typ})
	return &NotifyChannelIDData{ID: id}, nil
}

// UpdateNotifyChannel POST /monitoring/notify-channel/update（admin）：MON_009 →
// name 唯一（排除自身，MON_011）→ ruleIds → config；secret 省略或为空对象=保持
// 原密文，非空=整体替换（I-19）；type 不可改。成功 {channelId} + 审计。
func (s *Service) UpdateNotifyChannel(ctx context.Context, actor *authsvc.Identity, body NotifyChannelBody) (*NotifyChannelRef, error) {
	if s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	if body.ChannelID <= 0 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("channelId",
			"channelId 须为正整数", "channelId must be a positive integer"))
	}
	ch, err := s.notifyChannels.GetByID(ctx, body.ChannelID)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, errcode.ErrNotifyChannelNotFound
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || utf8.RuneCountInString(name) > notifyMaxNameLen {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("name",
			"渠道名称不能为空且不超过 64 字符", "Channel name is required and must not exceed 64 characters"))
	}
	other, err := s.notifyChannels.GetByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if other != nil && other.ID != ch.ID {
		return nil, errcode.ErrNotifyChannelNameTaken
	}
	ruleIDs := ch.RuleIDs
	if body.RuleIDs != nil {
		if ruleIDs, err = s.validateRuleRefs(ctx, body.RuleIDs); err != nil {
			return nil, err
		}
	}
	cfgJSON, secJSON, fields := validateChannelFields(ch.Type, body.Config, body.Secret, false)
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	cipher := ch.SecretCipher
	if secJSON != "" { // 非空机密整体替换；省略 / 空对象保持原密文（I-19）
		vault, verr := s.notifyVaultOrErr()
		if verr != nil {
			return nil, verr
		}
		sealed, serr := vault.Seal([]byte(secJSON))
		if serr != nil {
			return nil, serr
		}
		cipher = sealed
	}
	ch.Name = name
	if body.Enabled != nil {
		ch.Enabled = *body.Enabled
	}
	if body.NotifyRecover != nil {
		ch.NotifyRecover = *body.NotifyRecover
	}
	ch.RuleIDs = ruleIDs
	ch.Config = cfgJSON
	ch.SecretCipher = cipher
	if err := s.notifyChannels.Update(ctx, *ch, s.nowTime()); err != nil {
		if errors.Is(err, storemon.ErrNotifyChannelNameTaken) {
			return nil, errcode.ErrNotifyChannelNameTaken
		}
		if errors.Is(err, storemon.ErrNotifyChannelNotFound) {
			return nil, errcode.ErrNotifyChannelNotFound
		}
		return nil, err
	}
	s.writeAudit(ctx, actor, auditActionNotifyUpdate, auditObjectNotify, itoa(ch.ID), audit.ResultSuccess,
		map[string]any{"id": ch.ID, "name": ch.Name, "type": ch.Type})
	return &NotifyChannelRef{ChannelID: ch.ID}, nil
}

// DeleteNotifyChannel POST /monitoring/notify-channel/delete（admin）：删除渠道行
// （发送记录不级联，I-11）；成功 {channelId} + 审计 notify_channel_delete。
func (s *Service) DeleteNotifyChannel(ctx context.Context, actor *authsvc.Identity, channelID int64) (*NotifyChannelRef, error) {
	if s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	if channelID <= 0 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("channelId",
			"channelId 须为正整数", "channelId must be a positive integer"))
	}
	ch, err := s.notifyChannels.GetByID(ctx, channelID)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, errcode.ErrNotifyChannelNotFound
	}
	if err := s.notifyChannels.Delete(ctx, channelID); err != nil {
		if errors.Is(err, storemon.ErrNotifyChannelNotFound) {
			return nil, errcode.ErrNotifyChannelNotFound
		}
		return nil, err
	}
	s.writeAudit(ctx, actor, auditActionNotifyDelete, auditObjectNotify, itoa(ch.ID), audit.ResultSuccess,
		map[string]any{"id": ch.ID, "name": ch.Name, "type": ch.Type})
	return &NotifyChannelRef{ChannelID: channelID}, nil
}

// TestNotifyChannel POST /monitoring/notify-channel/test（admin）：同步发送一条
// 固定文本的测试消息（1 次尝试、超时 10s；停用渠道同样可测）；无论成败均追加
// 一条 kind=test 发送记录并写审计 notify_channel_test。
func (s *Service) TestNotifyChannel(ctx context.Context, actor *authsvc.Identity, channelID int64) (*NotifyTestData, error) {
	if s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	if channelID <= 0 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("channelId",
			"channelId 须为正整数", "channelId must be a positive integer"))
	}
	ch, err := s.notifyChannels.GetByID(ctx, channelID)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, errcode.ErrNotifyChannelNotFound
	}
	data := s.sendTestMessage(ctx, *ch)
	result := audit.ResultFailure
	if data.Success {
		result = audit.ResultSuccess
	}
	s.writeAudit(ctx, actor, auditActionNotifyTest, auditObjectNotify, itoa(ch.ID), result,
		map[string]any{"id": ch.ID, "name": ch.Name, "result": result})
	return data, nil
}

// sendTestMessage 测试消息发送 + 记录（同步、只尝试 1 次）。
func (s *Service) sendTestMessage(ctx context.Context, ch storemon.NotifyChannel) *NotifyTestData {
	start := time.Now()
	data := &NotifyTestData{}
	var sendErr error
	if s.notifier == nil {
		s.notifier = notifyx.New()
	}
	resolved, rerr := s.resolveChannel(ch)
	if rerr != nil {
		sendErr = errors.New(notifyMsgSecretUnreadable)
	} else {
		msg := notifyx.Message{
			Kind: notifyKindTest, Subject: testNotifySubject(), Hostname: hostnameOf(),
			At: start.UTC(), Text: testNotifyText(hostnameOf(), start.UTC()),
		}
		tctx, cancel := context.WithTimeout(ctx, s.notifyTimeoutOr())
		status, serr := s.notifier.Send(tctx, resolved, msg)
		cancel()
		sendErr = serr
		if status > 0 && serr == nil {
			data.HTTPStatus = &status
		} else if status > 0 {
			data.HTTPStatus = &status
		}
	}
	data.DurationMs = time.Since(start).Milliseconds()
	if data.DurationMs < 0 {
		data.DurationMs = 0
	}
	if sendErr != nil {
		es := clip(sendErr.Error(), 200)
		data.Error = &es
	} else {
		data.Success = true
	}
	s.recordNotifyLog(ctx, storemon.NotifyLog{
		Kind: notifyKindTest, ChannelID: ch.ID, ChannelName: ch.Name, ChannelType: ch.Type,
		Status: notifyStatusOf(data.Success), Attempts: 1, HTTPStatus: int64PtrOf(data.HTTPStatus),
		ErrorSummary: data.Error, DurationMs: data.DurationMs, CreatedAt: s.nowTime(),
	})
	return data
}

// ListNotifyLogs GET /monitoring/notify-log/list（两角色）：分页筛选，id 倒序；
// channelDeleted 读时派生（渠道已删除，I-11）。
func (s *Service) ListNotifyLogs(ctx context.Context, q NotifyLogQuery) (*NotifyLogListData, error) {
	if s.notifyLogs == nil || s.notifyChannels == nil {
		return nil, errcode.ErrInternal
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}
	var fields []errcode.FieldError
	switch q.Status {
	case "", notifyStatusOK, notifyStatusFail:
	default:
		fields = append(fields, errcode.Field("status", "status 非法（success|failure）", "Invalid status (success|failure)"))
	}
	switch q.Kind {
	case "", notifyKindAlert, notifyKindRecover, notifyKindTest:
	default:
		fields = append(fields, errcode.Field("kind", "kind 非法（alert|recover|test）", "Invalid kind (alert|recover|test)"))
	}
	filter := storemon.NotifyLogFilter{Status: q.Status, Kind: q.Kind}
	if q.ChannelID > 0 {
		filter.ChannelID = &q.ChannelID
	}
	if q.From != "" {
		t, err := time.Parse(time.RFC3339, q.From)
		if err != nil {
			fields = append(fields, errcode.Field("from", "from 须为 ISO-8601 时间", "from must be an ISO-8601 time"))
		} else {
			filter.From = &t
		}
	}
	if q.To != "" {
		t, err := time.Parse(time.RFC3339, q.To)
		if err != nil {
			fields = append(fields, errcode.Field("to", "to 须为 ISO-8601 时间", "to must be an ISO-8601 time"))
		} else {
			filter.To = &t
		}
	}
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	rows, total, err := s.notifyLogs.Search(ctx, filter, (q.Page-1)*q.PageSize, q.PageSize)
	if err != nil {
		return nil, err
	}
	channels, err := s.notifyChannels.List(ctx)
	if err != nil {
		return nil, err
	}
	alive := make(map[int64]bool, len(channels))
	for _, ch := range channels {
		alive[ch.ID] = true
	}
	items := make([]NotifyLogItem, 0, len(rows))
	for _, l := range rows {
		items = append(items, NotifyLogItem{
			ID: l.ID, Kind: l.Kind, ChannelID: l.ChannelID, ChannelName: l.ChannelName, ChannelType: l.ChannelType,
			ChannelDeleted: !alive[l.ChannelID], RuleID: l.RuleID, RuleLabel: l.RuleLabel, Status: l.Status,
			Attempts: l.Attempts, HTTPStatus: l.HTTPStatus, ErrorSummary: l.ErrorSummary,
			DurationMs: l.DurationMs, CreatedAt: formatTS(l.CreatedAt),
		})
	}
	return &NotifyLogListData{Items: items, Total: total}, nil
}

// recordNotifyLog 追加发送记录（唯一追加入口；失败只记日志不影响发送主流程）。
func (s *Service) recordNotifyLog(ctx context.Context, l storemon.NotifyLog) {
	if s.notifyLogs == nil {
		return
	}
	if _, err := s.notifyLogs.Append(ctx, l); err != nil {
		// 日志写入失败不阻断调用方：重试一次后放弃（沿 writeAudit 容错先例）。
		if _, err2 := s.notifyLogs.Append(ctx, l); err2 != nil {
			// 上下文可能已取消：尽力用后台上下文补偿一次由调用方保证。
			if ctx.Err() != nil {
				if _, err3 := s.notifyLogs.Append(context.Background(), l); err3 == nil {
					return
				}
			}
			// 失败只记运行日志。
			_ = err2
		}
	}
}

// validateRuleRefs 校验 ruleIds 每项为现存规则（I-10，AUTH_012 data.fields[ruleIds]）。
func (s *Service) validateRuleRefs(ctx context.Context, refs *[]int64) ([]int64, error) {
	if refs == nil {
		return []int64{}, nil
	}
	ids := *refs
	if len(ids) == 0 {
		return []int64{}, nil
	}
	existing := map[int64]bool{}
	if s.rules != nil {
		rows, err := s.rules.ListAlertRules(ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			existing[row.ID] = true
		}
	}
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || !existing[id] || seen[id] {
			return nil, errcode.ErrValidation.WithFields(errcode.Field("ruleIds",
				"ruleIds 含不存在或重复的规则标识", "ruleIds contains a non-existent or duplicate rule id"))
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

// resolveChannel 渠道行 → 适配器入参（解密机密——明文只在发送协程内存态存在，用毕即弃）。
func (s *Service) resolveChannel(ch storemon.NotifyChannel) (notifyx.Channel, error) {
	if len(ch.SecretCipher) == 0 {
		return notifyx.Channel{}, errors.New("secret is not set")
	}
	vault, err := s.notifyVaultOrErr()
	if err != nil {
		return notifyx.Channel{}, err
	}
	plain, err := vault.Open(ch.SecretCipher)
	if err != nil {
		return notifyx.Channel{}, err
	}
	var sec channelSecret
	if err := json.Unmarshal(plain, &sec); err != nil {
		return notifyx.Channel{}, fmt.Errorf("invalid secret JSON: %w", err)
	}
	out := notifyx.Channel{Type: ch.Type}
	out.Secret = notifyx.Secret{
		Password: sec.Password, Headers: sec.Headers, WebhookURL: sec.WebhookURL,
		SignSecret: sec.SignSecret, BotToken: sec.BotToken,
	}
	switch ch.Type {
	case "smtp":
		var cfg smtpConfig
		if err := json.Unmarshal([]byte(ch.Config), &cfg); err != nil {
			return notifyx.Channel{}, fmt.Errorf("invalid smtp config: %w", err)
		}
		out.Config = notifyx.Config{
			Host: cfg.Host, Port: cfg.Port, Encryption: cfg.Encryption,
			Username: cfg.Username, From: cfg.From, Recipients: cfg.Recipients,
		}
	case "webhook":
		var cfg webhookConfig
		if err := json.Unmarshal([]byte(ch.Config), &cfg); err != nil {
			return notifyx.Channel{}, fmt.Errorf("invalid webhook config: %w", err)
		}
		out.Config = notifyx.Config{URL: cfg.URL, Method: cfg.Method}
	case "telegram":
		var cfg telegramConfig
		if err := json.Unmarshal([]byte(ch.Config), &cfg); err != nil {
			return notifyx.Channel{}, fmt.Errorf("invalid telegram config: %w", err)
		}
		out.Config = notifyx.Config{ChatID: cfg.ChatID}
	}
	return out, nil
}

// ---- 字段矩阵校验（ChannelValidator，D-15 / §4.5.1 按类型字段矩阵）----

// validateChannelFields 按 type 校验 config / secret 并返回规范化 JSON；secret 为
// 空或仅含 null 字段且 !requireSecret 时返回空串（更新时保持原密文）。
func validateChannelFields(typ string, cfg, sec map[string]json.RawMessage, requireSecret bool) (string, string, []errcode.FieldError) {
	var fields []errcode.FieldError
	add := func(field, zh, en string) {
		fields = append(fields, errcode.Field(field, zh, en))
	}
	hasSecretInput := false
	for k, v := range sec {
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			continue
		}
		_ = k
		hasSecretInput = true
		break
	}
	if !hasSecretInput && requireSecret {
		hasSecretInput = true // 创建时机密为空：按缺必填项逐字段报错
	}
	var secretJSON string
	switch typ {
	case "smtp":
		var c smtpConfig
		c.Encryption = "starttls"
		if s, present, ok := rawStr(cfg, "host"); !ok {
			add("config.host", "host 须为字符串", "host must be a string")
		} else if present && strings.TrimSpace(s) != "" {
			c.Host = strings.TrimSpace(s)
		} else {
			add("config.host", "请填写 SMTP 主机", "SMTP host is required")
		}
		if f, present, ok := rawFloat(cfg, "port"); !ok {
			add("config.port", "port 须为整数", "port must be an integer")
		} else if !present || f != float64(int(f)) || int(f) < 1 || int(f) > 65535 {
			add("config.port", "port 须为 1 到 65535 的整数", "port must be an integer between 1 and 65535")
		} else {
			c.Port = int(f)
		}
		if s, present, ok := rawStr(cfg, "encryption"); !ok {
			add("config.encryption", "encryption 须为字符串", "encryption must be a string")
		} else if present && strings.TrimSpace(s) != "" {
			e := strings.ToLower(strings.TrimSpace(s))
			if !notifyEncryptions[e] {
				add("config.encryption", "encryption 只能是 none、starttls、ssl 或 auto",
					"encryption must be one of none, starttls, ssl, auto")
			} else {
				c.Encryption = e
			}
		}
		if s, present, ok := rawStr(cfg, "username"); !ok {
			add("config.username", "username 须为字符串", "username must be a string")
		} else if present && strings.TrimSpace(s) != "" {
			c.Username = strings.TrimSpace(s)
		} else {
			add("config.username", "请填写 SMTP 用户名", "SMTP username is required")
		}
		if s, present, ok := rawStr(cfg, "from"); !ok {
			add("config.from", "from 须为字符串", "from must be a string")
		} else if present && strings.TrimSpace(s) != "" && strings.Contains(s, "@") {
			c.From = strings.TrimSpace(s)
		} else {
			add("config.from", "请填写合法的发件人邮箱", "A valid sender address is required")
		}
		if list, present, ok := rawStrSlice(cfg, "recipients"); !ok {
			add("config.recipients", "recipients 须为字符串数组", "recipients must be an array of strings")
		} else if !present || len(list) == 0 {
			add("config.recipients", "请至少填写一个收件人", "At least one recipient is required")
		} else if len(list) > notifyMaxRecipients {
			add("config.recipients", "收件人不能超过 20 个", "At most 20 recipients are allowed")
		} else {
			bad := false
			for _, r := range list {
				if strings.TrimSpace(r) == "" || !strings.Contains(r, "@") {
					bad = true
					break
				}
			}
			if bad {
				add("config.recipients", "收件人须为合法邮箱地址", "Recipients must be valid email addresses")
			} else {
				c.Recipients = list
			}
		}
		secOut := channelSecret{}
		if hasSecretInput {
			if str, present, ok := rawStr(sec, "password"); !ok {
				add("secret.password", "password 须为字符串", "password must be a string")
			} else if present && str != "" {
				secOut.Password = str
			} else {
				add("secret.password", "请填写 SMTP 密码", "SMTP password is required")
			}
		}
		if hasSecretInput && secOut.Password != "" {
			if b, err := json.Marshal(secOut); err == nil {
				secretJSON = string(b)
			}
		}
		b, _ := json.Marshal(c)
		return string(b), secretJSON, fields
	case "webhook":
		var c webhookConfig
		c.Method = "POST"
		if s, present, ok := rawStr(cfg, "url"); !ok || !present || !isHTTPSURL(s) {
			add("config.url", "地址必须以 https 开头且为合法地址", "URL must be a valid address starting with https://")
		} else {
			c.URL = strings.TrimSpace(s)
		}
		if s, present, ok := rawStr(cfg, "method"); !ok {
			add("config.method", "method 须为字符串", "method must be a string")
		} else if present && strings.TrimSpace(s) != "" {
			m := strings.ToUpper(strings.TrimSpace(s))
			if m != "GET" && m != "POST" {
				add("config.method", "method 只能是 GET 或 POST", "method must be GET or POST")
			} else {
				c.Method = m
			}
		}
		var secOut channelSecret
		if hasSecretInput {
			if headers, present, ok := rawStrMap(sec, "headers"); !ok {
				add("secret.headers", "headers 须为字符串键值对象", "headers must be a string map")
			} else if present && len(headers) > 0 {
				secOut.Headers = headers
			}
			if len(fields) == 0 {
				b, _ := json.Marshal(secOut)
				secretJSON = string(b)
			}
		}
		b, _ := json.Marshal(c)
		return string(b), secretJSON, fields
	case "wecom", "dingtalk", "feishu":
		var secOut channelSecret
		if hasSecretInput {
			if s, present, ok := rawStr(sec, "webhookUrl"); !ok || !present || !isHTTPSURL(s) {
				add("secret.webhookUrl", "地址必须以 https 开头且为合法地址", "URL must be a valid address starting with https://")
			} else {
				secOut.WebhookURL = strings.TrimSpace(s)
			}
			if typ != "wecom" {
				if s, present, ok := rawStr(sec, "signSecret"); !ok {
					add("secret.signSecret", "signSecret 须为字符串", "signSecret must be a string")
				} else if present {
					secOut.SignSecret = s
				}
			}
			if len(fields) == 0 {
				b, _ := json.Marshal(secOut)
				secretJSON = string(b)
			}
		}
		return "{}", secretJSON, fields
	case "telegram":
		var c telegramConfig
		if s, present, ok := rawStr(cfg, "chatId"); !ok {
			add("config.chatId", "chatId 须为字符串", "chatId must be a string")
		} else if present && strings.TrimSpace(s) != "" {
			c.ChatID = strings.TrimSpace(s)
		} else {
			add("config.chatId", "请填写 chatId", "chatId is required")
		}
		var secOut channelSecret
		if hasSecretInput {
			if s, present, ok := rawStr(sec, "botToken"); !ok {
				add("secret.botToken", "botToken 须为字符串", "botToken must be a string")
			} else if present && strings.TrimSpace(s) != "" {
				secOut.BotToken = strings.TrimSpace(s)
			} else {
				add("secret.botToken", "请填写 botToken", "botToken is required")
			}
			if len(fields) == 0 {
				b, _ := json.Marshal(secOut)
				secretJSON = string(b)
			}
		}
		b, _ := json.Marshal(c)
		return string(b), secretJSON, fields
	}
	add("type", "渠道类型非法", "Invalid channel type")
	return "{}", "", fields
}

func rawStr(m map[string]json.RawMessage, key string) (string, bool, bool) {
	raw, ok := m[key]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", false, true
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", true, false
	}
	return s, true, true
}

func rawFloat(m map[string]json.RawMessage, key string) (float64, bool, bool) {
	raw, ok := m[key]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return 0, false, true
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil {
		return 0, true, false
	}
	return f, true, true
}

func rawStrSlice(m map[string]json.RawMessage, key string) ([]string, bool, bool) {
	raw, ok := m[key]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, false, true
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, true, false
	}
	return out, true, true
}

func rawStrMap(m map[string]json.RawMessage, key string) (map[string]string, bool, bool) {
	raw, ok := m[key]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, false, true
	}
	var out map[string]string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, true, false
	}
	return out, true, true
}

func isHTTPSURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Scheme == "https" && u.Host != ""
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func notifyStatusOf(ok bool) string {
	if ok {
		return notifyStatusOK
	}
	return notifyStatusFail
}

func int64PtrOf(p *int) *int64 {
	if p == nil {
		return nil
	}
	v := int64(*p)
	return &v
}

func (s *Service) notifyTimeoutOr() time.Duration {
	if s.notifyTimeout > 0 {
		return s.notifyTimeout
	}
	return notifyx.SendTimeout
}
