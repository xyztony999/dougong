package fileman

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"log/slog"
	"math"
	"strconv"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

// QuotaService（v1.3 D-23/D-24，api-file-manager.md §4.5）：面板级目录配额
// （软配额：超限只告警不阻断写入；不做文件系统级硬配额）与告警记录。
// QuotaEvaluator 为后台定时评估循环（main 以 goroutine 编排）。

// QuotaCreateRequest 是 POST /files/quota/create 请求。
type QuotaCreateRequest struct {
	Path        string `json:"path"`
	LimitBytes  *int64 `json:"limitBytes"`
	WarnPercent *int   `json:"warnPercent"`
	Enabled     *bool  `json:"enabled"`
}

// QuotaUpdateRequest 是 POST /files/quota/update 请求（path 不可改）。
type QuotaUpdateRequest struct {
	ID          int64  `json:"id"`
	LimitBytes  *int64 `json:"limitBytes"`
	WarnPercent *int   `json:"warnPercent"`
	Enabled     *bool  `json:"enabled"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// quotaItemFromRow 由持久化行组装响应项（usedPercent 由 last_used_bytes*100/
// limit_bytes 计算，未评估为 null）。
func quotaItemFromRow(q storefileman.DirQuota) QuotaItem {
	item := QuotaItem{
		ID:          q.ID,
		Path:        q.Path,
		LimitBytes:  q.LimitBytes,
		WarnPercent: q.WarnPercent,
		Enabled:     q.Enabled,
		Status:      q.LastStatus,
		UsedBytes:   q.LastUsedBytes,
		FileCount:   q.LastFileCount,
		DirCount:    q.LastDirCount,
		Partial:     q.LastPartial,
		LastError:   q.LastError,
		CreatedAt:   formatTS(q.CreatedAt),
		UpdatedAt:   formatTS(q.UpdatedAt),
	}
	if q.LastUsedBytes != nil && q.LimitBytes > 0 {
		p := round2(float64(*q.LastUsedBytes) * 100 / float64(q.LimitBytes))
		item.UsedPercent = &p
	}
	if q.LastEvaluatedAt != nil {
		v := formatTS(*q.LastEvaluatedAt)
		item.LastEvaluatedAt = &v
	}
	return item
}

func quotaAlertItemFromRow(a storefileman.DirQuotaAlert) QuotaAlertItem {
	return QuotaAlertItem{
		ID:          a.ID,
		QuotaID:     a.QuotaID,
		Path:        a.Path,
		Level:       a.Level,
		UsedBytes:   a.UsedBytes,
		LimitBytes:  a.LimitBytes,
		UsedPercent: a.UsedPercent,
		CreatedAt:   formatTS(a.CreatedAt),
	}
}

// QuotaList GET /files/quota/list（admin+readonly）：配额清单 + 最近统计 + 汇总。
func (s *Service) QuotaList(ctx context.Context) (*QuotaListData, error) {
	rows, err := s.store.Quota().List(ctx)
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	items := make([]QuotaItem, 0, len(rows))
	totals := QuotaTotals{Count: len(rows)}
	for _, r := range rows {
		items = append(items, quotaItemFromRow(r))
		switch {
		case r.LastStatus == nil:
			totals.PendingCount++
		case *r.LastStatus == storefileman.QuotaStatusExceeded:
			totals.ExceededCount++
		case *r.LastStatus == storefileman.QuotaStatusWarning:
			totals.WarningCount++
		case *r.LastStatus == storefileman.QuotaStatusUnavailable:
			totals.UnavailableCount++
		case *r.LastStatus == storefileman.QuotaStatusOK:
			totals.OKCount++
		}
	}
	return &QuotaListData{Items: items, Totals: totals, GeneratedAt: formatTS(s.clock())}, nil
}

// QuotaUsage GET /files/quota/usage（admin+readonly）：任意受管根目录即时
// 占用统计（不落库、不告警；受请求 ctx 控制）。
func (s *Service) QuotaUsage(ctx context.Context, path string) (*QuotaUsageData, error) {
	real, err := s.guard.Resolve(path)
	if err != nil {
		return nil, s.mapResolveErr(err, errcode.ErrFileEntryNotFound)
	}
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		if errors.Is(err, ErrEntryNotExist) {
			return nil, errcode.ErrFileEntryNotFound
		}
		return nil, s.mapFSErr(err)
	}
	if snap.EntryType != TypeDirectory {
		return nil, errcode.ErrFileNotADirectory
	}
	excluded := s.guard.Snapshot().ExcludedDirs
	res, werr := s.gw.WalkUsage(ctx, real, excluded)
	if werr != nil {
		if errors.Is(werr, ErrEntryNotExist) {
			return nil, errcode.ErrFileEntryNotFound
		}
		if errors.Is(werr, ErrNotADirectory) {
			return nil, errcode.ErrFileNotADirectory
		}
		return nil, s.mapFSErr(werr)
	}
	var errVal *string
	if res.ErrReason != "" {
		reason := res.ErrReason
		errVal = &reason
	} else if res.Partial {
		reason := "read_error"
		errVal = &reason
	}
	return &QuotaUsageData{
		Path:        real,
		UsedBytes:   res.Bytes,
		FileCount:   res.Files,
		DirCount:    res.Dirs,
		Partial:     res.Partial,
		Error:       errVal,
		GeneratedAt: formatTS(s.clock()),
	}, nil
}

// QuotaAlertList GET /files/quota/alert-list（admin+readonly）：告警记录。
// limit=0 表示缺省 50；上限 200。
func (s *Service) QuotaAlertList(ctx context.Context, limit int) (*QuotaAlertListData, error) {
	if limit == 0 {
		limit = QuotaAlertListDefault
	}
	if limit < 1 || limit > QuotaAlertListMax {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"limit", "limit 须在 1~200 之间", "limit must be between 1 and 200"))
	}
	rows, err := s.store.Quota().ListAlerts(ctx, limit)
	if err != nil {
		return nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	items := make([]QuotaAlertItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, quotaAlertItemFromRow(r))
	}
	return &QuotaAlertListData{Items: items, Total: len(items), GeneratedAt: formatTS(s.clock())}, nil
}

// QuotaCreate POST /files/quota/create（admin+CSRF）：校验（路径/范围/唯一）
// → INSERT + 审计同事务 → 返回配额项（status=null 待后台评估）。
func (s *Service) QuotaCreate(ctx context.Context, actor *authsvc.Identity, req QuotaCreateRequest) (*QuotaItem, error) {
	action := ActionQuotaCreated
	fail := func(err error) error {
		if isScopeReject(err) {
			return err
		}
		s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeDirQuota,
			req.Path, audit.ResultFailure, detailError(err))
		return err
	}
	real, err := s.guard.Resolve(req.Path)
	if err != nil {
		return nil, fail(s.mapResolveErr(err, errcode.ErrFileEntryNotFound))
	}
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		if errors.Is(err, ErrEntryNotExist) {
			return nil, fail(errcode.ErrFileEntryNotFound)
		}
		return nil, fail(s.mapFSErr(err))
	}
	if snap.EntryType != TypeDirectory {
		return nil, fail(errcode.ErrFileNotADirectory)
	}
	if req.LimitBytes == nil || *req.LimitBytes < QuotaLimitMin || *req.LimitBytes > QuotaLimitMax {
		return nil, fail(errcode.ErrValidation.WithFields(errcode.Field(
			"limitBytes", "容量上限须在 1MiB~10TiB 之间（字节）",
			"Capacity limit must be between 1MiB and 10TiB (bytes)")))
	}
	warn := QuotaWarnPercentDefault
	if req.WarnPercent != nil {
		warn = *req.WarnPercent
	}
	if warn < QuotaWarnPercentMin || warn > QuotaWarnPercentMax {
		return nil, fail(errcode.ErrValidation.WithFields(errcode.Field(
			"warnPercent", "预警阈值须在 1~99 之间", "Warning threshold must be between 1 and 99")))
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	if existing, gerr := s.store.Quota().GetByPath(ctx, real); gerr == nil {
		return nil, fail(errcode.ErrFileQuotaExists.WithData(map[string]any{"path": existing.Path}))
	} else if !errors.Is(gerr, sql.ErrNoRows) {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	now := s.clock()
	q := storefileman.DirQuota{
		Path: real, LimitBytes: *req.LimitBytes, WarnPercent: warn, Enabled: enabled,
	}
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	defer func() {
		if rerr := tx.Rollback(); rerr != nil && !errors.Is(rerr, sql.ErrTxDone) {
			slog.WarnContext(ctx, "file-manager: quota create tx rollback", "err", rerr)
		}
	}()
	if err := tx.Quota().Insert(ctx, &q, now); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	objID := strconv.FormatInt(q.ID, 10)
	detail := map[string]any{
		"id": q.ID, "path": q.Path, "limitBytes": q.LimitBytes,
		"warnPercent": q.WarnPercent, "enabled": q.Enabled,
	}
	if err := tx.Audit().Append(ctx, buildAuditEntry(actor, audit.CategoryChange, action,
		ObjectTypeDirQuota, objID, audit.ResultSuccess, detail), now); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	if err := tx.Commit(); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	item := quotaItemFromRow(q)
	return &item, nil
}

// QuotaUpdate POST /files/quota/update（admin+CSRF）：编辑配额（path 不可改；
// 至少一项；无变化幂等成功不记审计）。
func (s *Service) QuotaUpdate(ctx context.Context, actor *authsvc.Identity, req QuotaUpdateRequest) (*QuotaItem, error) {
	action := ActionQuotaUpdated
	fail := func(err error) error {
		s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeDirQuota,
			strconv.FormatInt(req.ID, 10), audit.ResultFailure, detailError(err))
		return err
	}
	q, err := s.store.Quota().GetByID(ctx, req.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fail(errcode.ErrFileQuotaNotFound)
		}
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	if req.LimitBytes == nil && req.WarnPercent == nil && req.Enabled == nil {
		return nil, fail(errcode.ErrValidation.WithFields(errcode.Field(
			"values", "至少提供 limitBytes/warnPercent/enabled 之一",
			"Provide at least one of limitBytes, warnPercent, enabled")))
	}
	var changed []string
	if req.LimitBytes != nil {
		if *req.LimitBytes < QuotaLimitMin || *req.LimitBytes > QuotaLimitMax {
			return nil, fail(errcode.ErrValidation.WithFields(errcode.Field(
				"limitBytes", "容量上限须在 1MiB~10TiB 之间（字节）",
				"Capacity limit must be between 1MiB and 10TiB (bytes)")))
		}
		if *req.LimitBytes != q.LimitBytes {
			q.LimitBytes = *req.LimitBytes
			changed = append(changed, "limitBytes")
		}
	}
	if req.WarnPercent != nil {
		if *req.WarnPercent < QuotaWarnPercentMin || *req.WarnPercent > QuotaWarnPercentMax {
			return nil, fail(errcode.ErrValidation.WithFields(errcode.Field(
				"warnPercent", "预警阈值须在 1~99 之间", "Warning threshold must be between 1 and 99")))
		}
		if *req.WarnPercent != q.WarnPercent {
			q.WarnPercent = *req.WarnPercent
			changed = append(changed, "warnPercent")
		}
	}
	if req.Enabled != nil && *req.Enabled != q.Enabled {
		q.Enabled = *req.Enabled
		changed = append(changed, "enabled")
	}
	if len(changed) == 0 {
		item := quotaItemFromRow(q)
		return &item, nil // 无变化幂等成功（不记审计）
	}
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	defer func() {
		if rerr := tx.Rollback(); rerr != nil && !errors.Is(rerr, sql.ErrTxDone) {
			slog.WarnContext(ctx, "file-manager: quota update tx rollback", "err", rerr)
		}
	}()
	if err := tx.Quota().Update(ctx, q, now); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	objID := strconv.FormatInt(q.ID, 10)
	detail := map[string]any{
		"id": q.ID, "changed": changed, "limitBytes": q.LimitBytes,
		"warnPercent": q.WarnPercent, "enabled": q.Enabled,
	}
	if err := tx.Audit().Append(ctx, buildAuditEntry(actor, audit.CategoryChange, action,
		ObjectTypeDirQuota, objID, audit.ResultSuccess, detail), now); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	if err := tx.Commit(); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	q.UpdatedAt = now
	item := quotaItemFromRow(q)
	return &item, nil
}

// QuotaDelete POST /files/quota/delete（admin+CSRF）：删除配额并级联删除其
// 告警记录（同事务审计）。
func (s *Service) QuotaDelete(ctx context.Context, actor *authsvc.Identity, id int64) (*QuotaDeleteData, error) {
	action := ActionQuotaDeleted
	fail := func(err error) error {
		s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeDirQuota,
			strconv.FormatInt(id, 10), audit.ResultFailure, detailError(err))
		return err
	}
	q, err := s.store.Quota().GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fail(errcode.ErrFileQuotaNotFound)
		}
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	now := s.clock()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	defer func() {
		if rerr := tx.Rollback(); rerr != nil && !errors.Is(rerr, sql.ErrTxDone) {
			slog.WarnContext(ctx, "file-manager: quota delete tx rollback", "err", rerr)
		}
	}()
	deletedAlerts, err := tx.Quota().DeleteAlerts(ctx, id)
	if err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	if err := tx.Quota().Delete(ctx, id); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	objID := strconv.FormatInt(id, 10)
	if err := tx.Audit().Append(ctx, buildAuditEntry(actor, audit.CategoryChange, action,
		ObjectTypeDirQuota, objID, audit.ResultSuccess,
		map[string]any{"id": id, "path": q.Path}), now); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	if err := tx.Commit(); err != nil {
		return nil, fail(errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"}))
	}
	return &QuotaDeleteData{ID: id, DeletedAlerts: deletedAlerts}, nil
}

// QuotaRefresh POST /files/quota/refresh（admin+CSRF）：同步评估某配额（不
// 记审计——统计动作，D-25）；返回最新配额项与本次新增告警摘要。
func (s *Service) QuotaRefresh(ctx context.Context, id int64) (*QuotaRefreshData, error) {
	item, alerts, err := s.EvaluateOne(ctx, id)
	if err != nil {
		return nil, err
	}
	items := make([]QuotaAlertItem, 0, len(alerts))
	for _, a := range alerts {
		items = append(items, quotaAlertItemFromRow(a))
	}
	return &QuotaRefreshData{Item: item, AlertsAdded: items}, nil
}

// alertLevelFor 状态跃迁告警等级（D-24 ④）；无跃迁返回空串。
func alertLevelFor(prev, next string) string {
	if next == storefileman.QuotaStatusUnavailable {
		return ""
	}
	switch prev {
	case storefileman.QuotaStatusWarning:
		switch next {
		case storefileman.QuotaStatusExceeded:
			return storefileman.QuotaAlertExceeded
		case storefileman.QuotaStatusOK:
			return storefileman.QuotaAlertRecovered
		}
	case storefileman.QuotaStatusExceeded:
		switch next {
		case storefileman.QuotaStatusWarning:
			return storefileman.QuotaAlertWarning
		case storefileman.QuotaStatusOK:
			return storefileman.QuotaAlertRecovered
		}
	default: // "", ok, unavailable
		switch next {
		case storefileman.QuotaStatusWarning:
			return storefileman.QuotaAlertWarning
		case storefileman.QuotaStatusExceeded:
			return storefileman.QuotaAlertExceeded
		}
	}
	return ""
}

// EvaluateOne 评估单个配额（手动刷新与后台循环共用；串行互斥；单次超时
// QUOTA_EVAL_TIMEOUT）。状态跃迁时追加告警并裁剪至 200 条。
func (s *Service) EvaluateOne(ctx context.Context, id int64) (QuotaItem, []storefileman.DirQuotaAlert, error) {
	s.quotaEvalMu.Lock()
	defer s.quotaEvalMu.Unlock()
	q, err := s.store.Quota().GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return QuotaItem{}, nil, errcode.ErrFileQuotaNotFound
		}
		return QuotaItem{}, nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	ev := s.evaluateUsage(ctx, q.Path)
	var status string
	used, files, dirs, partial := ev.used, ev.files, ev.dirs, ev.partial
	var lastErr *string
	if ev.unavailable {
		status = storefileman.QuotaStatusUnavailable
		reason := ev.reason
		lastErr = &reason
	} else {
		status = classifyQuota(ev.used, q.LimitBytes, q.WarnPercent)
		lastErr = ev.lastErr
	}
	now := s.clock()
	prev := ""
	if q.LastStatus != nil {
		prev = *q.LastStatus
	}
	level := alertLevelFor(prev, status)
	var alerts []storefileman.DirQuotaAlert
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		slog.WarnContext(ctx, "file-manager: quota eval begin tx", "id", id, "err", err)
		return QuotaItem{}, nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	defer func() {
		if rerr := tx.Rollback(); rerr != nil && !errors.Is(rerr, sql.ErrTxDone) {
			slog.WarnContext(ctx, "file-manager: quota eval tx rollback", "id", id, "err", rerr)
		}
	}()
	if err := tx.Quota().UpdateEval(ctx, id, status, used, files, dirs, partial, lastErr, now); err != nil {
		slog.WarnContext(ctx, "file-manager: quota eval update failed", "id", id, "err", err)
		return QuotaItem{}, nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	if level != "" && q.LimitBytes > 0 {
		a := storefileman.DirQuotaAlert{
			QuotaID:     q.ID,
			Path:        q.Path,
			Level:       level,
			UsedBytes:   used,
			LimitBytes:  q.LimitBytes,
			UsedPercent: round2(float64(used) * 100 / float64(q.LimitBytes)),
		}
		if err := tx.Quota().InsertAlert(ctx, &a, now); err != nil {
			slog.WarnContext(ctx, "file-manager: quota alert insert failed", "id", id, "err", err)
			return QuotaItem{}, nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
		}
		if _, perr := tx.Quota().PruneAlerts(ctx, QuotaAlertKeep); perr != nil {
			slog.WarnContext(ctx, "file-manager: quota alert prune failed", "id", id, "err", perr)
		}
		a.CreatedAt = now
		alerts = append(alerts, a)
	}
	if err := tx.Commit(); err != nil {
		slog.WarnContext(ctx, "file-manager: quota eval commit failed", "id", id, "err", err)
		return QuotaItem{}, nil, errcode.ErrFilesystem.WithData(ReasonData{Reason: "db_error"})
	}
	q.LastStatus = &status
	q.LastUsedBytes = &used
	q.LastFileCount = &files
	q.LastDirCount = &dirs
	q.LastPartial = partial
	q.LastError = lastErr
	q.LastEvaluatedAt = &now
	q.UpdatedAt = now
	return quotaItemFromRow(q), alerts, nil
}

// usageEval 是一次配额占用统计的中间结论。
type usageEval struct {
	unavailable bool
	reason      string
	used        int64
	files       int64
	dirs        int64
	partial     bool
	lastErr     *string
}

// evaluateUsage 统计配额目录占用（D-24 ①）；不可得时返回 unavailable + reason。
func (s *Service) evaluateUsage(ctx context.Context, path string) usageEval {
	ectx, cancel := context.WithTimeout(ctx, s.quotaEvalTimeout)
	defer cancel()
	real, err := s.guard.Resolve(path)
	if err != nil {
		reason := "read_error"
		switch {
		case isScopeReject(err):
			reason = "out_of_scope"
		case errors.Is(err, fs.ErrNotExist):
			reason = "not_found"
		}
		return usageEval{unavailable: true, reason: reason}
	}
	snap, serr := s.gw.Stat(ectx, real)
	if serr != nil {
		reason := "read_error"
		if errors.Is(serr, ErrEntryNotExist) {
			reason = "not_found"
		} else if errors.Is(serr, ErrNotADirectory) {
			reason = "not_directory"
		}
		return usageEval{unavailable: true, reason: reason}
	}
	if snap.EntryType != TypeDirectory {
		return usageEval{unavailable: true, reason: "not_directory"}
	}
	excluded := s.guard.Snapshot().ExcludedDirs
	res, werr := s.gw.WalkUsage(ectx, real, excluded)
	if werr != nil {
		reason := "read_error"
		switch {
		case errors.Is(werr, ErrEntryNotExist):
			reason = "not_found"
		case errors.Is(werr, ErrNotADirectory):
			reason = "not_directory"
		case errors.Is(werr, context.DeadlineExceeded):
			reason = "timeout"
		}
		return usageEval{unavailable: true, reason: reason}
	}
	if ectx.Err() == context.DeadlineExceeded || res.ErrReason == "timeout" {
		return usageEval{
			unavailable: true, reason: "timeout",
			used: res.Bytes, files: res.Files, dirs: res.Dirs, partial: true,
		}
	}
	ev := usageEval{used: res.Bytes, files: res.Files, dirs: res.Dirs, partial: res.Partial}
	if res.Partial {
		reason := res.ErrReason
		if reason == "" {
			reason = "read_error"
		}
		ev.lastErr = &reason
	}
	return ev
}

// classifyQuota 根据统计结果与阈值派生状态（exceeded > warning > ok；
// 与 evaluateUsage 拆分便于测试）。
func classifyQuota(used, limit int64, warnPercent int) string {
	if limit <= 0 {
		return storefileman.QuotaStatusOK
	}
	if used >= limit {
		return storefileman.QuotaStatusExceeded
	}
	if used*100 >= limit*int64(warnPercent) {
		return storefileman.QuotaStatusWarning
	}
	return storefileman.QuotaStatusOK
}

// RunQuotaEvaluator 后台配额定时评估循环（main 以 goroutine 编排；启动后
// QUOTA_EVAL_FIRST_DELAY 首轮、此后每 QUOTA_EVAL_INTERVAL 一轮；ctx 取消即
// 退出）。评估结果落库失败只记日志、不崩溃。
func (s *Service) RunQuotaEvaluator(ctx context.Context) error {
	first := time.NewTimer(s.quotaEvalFirstDelay)
	defer first.Stop()
	select {
	case <-ctx.Done():
		return nil
	case <-first.C:
	}
	s.evaluateAllQuotas(ctx)
	ticker := time.NewTicker(s.quotaEvalInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.evaluateAllQuotas(ctx)
		}
	}
}

func (s *Service) evaluateAllQuotas(ctx context.Context) {
	rows, err := s.store.Quota().List(ctx)
	if err != nil {
		slog.WarnContext(ctx, "file-manager: list quotas for evaluator failed", "err", err)
		return
	}
	for _, q := range rows {
		if !q.Enabled {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		if _, _, eerr := s.EvaluateOne(ctx, q.ID); eerr != nil {
			slog.WarnContext(ctx, "file-manager: quota evaluation failed", "id", q.ID, "err", eerr)
		}
	}
}
