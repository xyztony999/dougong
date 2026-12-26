package migration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// Service 是迁移模块应用服务门面（13 接口业务承载 + CLI 复用同一 service 层）。
type Service struct {
	store    *storemig.Store
	dataDir  string
	btRoot   string
	clock    func() time.Time
	platform Platform
	fs       FileOps

	sysd                 SysdGateway
	envRegistry          ExternalEnvRegistry
	pkg                  StandardPackageGateway
	siteRegistry         NginxAdoptionSourceRegistry
	dbRegistry           ExternalInstanceRegistry
	cronImporter         BtCronImporter
	fwImporter           BtFirewallRuleImporter
	nodeAdopter          NodeProjectAdopter
	facts                ProviderFacts
	switchOps            SwitchOps
	crontab              CrontabReader
	firewall             FirewallBackendSource
	docker               DockerReader
	credProbe            func(ctx context.Context, engine, host string, port int, socket string) bool
	spawn                func(func())
	providerTimeout      time.Duration
	taskTimeout          time.Duration
	switchInstallTimeout time.Duration

	pins sync.Map // taskID → taskPin（进程内任务创建选项；重启后不续跑，丢失安全）
}

// taskPin 是任务创建时传入 worker 的进程内选项（不落库；重启丢失偏向安全）。
type taskPin struct {
	PruneOldSnapshots        bool
	UninstallStandardPackage bool
}

// Options 是构造选项（全部可选；nil 依赖回落到未装配占位或默认实现）。
type Options struct {
	DataDir              string
	BTRoot               string
	Clock                func() time.Time
	Platform             *Platform
	FS                   FileOps
	Sysd                 SysdGateway
	EnvRegistry          ExternalEnvRegistry
	Packages             StandardPackageGateway
	SiteRegistry         NginxAdoptionSourceRegistry
	DBRegistry           ExternalInstanceRegistry
	CronImporter         BtCronImporter
	FirewallImporter     BtFirewallRuleImporter
	NodeAdopter          NodeProjectAdopter
	Facts                ProviderFacts
	SwitchOps            SwitchOps
	Crontab              CrontabReader
	FirewallBackend      FirewallBackendSource
	Docker               DockerReader
	CredentialProbe      func(ctx context.Context, engine, host string, port int, socket string) bool
	Spawn                func(func())
	ProviderTimeout      time.Duration
	TaskTimeout          time.Duration
	SwitchInstallTimeout time.Duration
}

// New 构造迁移服务。
func New(store *storemig.Store, opts Options) *Service {
	p := DefaultPlatform()
	if opts.Platform != nil {
		p = *opts.Platform
	}
	fs := opts.FS
	if fs == nil {
		fs = OSFileOps{}
	}
	s := &Service{
		store:                store,
		dataDir:              opts.DataDir,
		btRoot:               opts.BTRoot,
		clock:                opts.Clock,
		platform:             p,
		fs:                   fs,
		sysd:                 opts.Sysd,
		envRegistry:          opts.EnvRegistry,
		pkg:                  opts.Packages,
		siteRegistry:         opts.SiteRegistry,
		dbRegistry:           opts.DBRegistry,
		cronImporter:         opts.CronImporter,
		fwImporter:           opts.FirewallImporter,
		nodeAdopter:          opts.NodeAdopter,
		facts:                opts.Facts,
		switchOps:            opts.SwitchOps,
		crontab:              opts.Crontab,
		firewall:             opts.FirewallBackend,
		docker:               opts.Docker,
		credProbe:            opts.CredentialProbe,
		spawn:                opts.Spawn,
		providerTimeout:      opts.ProviderTimeout,
		taskTimeout:          opts.TaskTimeout,
		switchInstallTimeout: opts.SwitchInstallTimeout,
	}
	if s.clock == nil {
		s.clock = time.Now
	}
	if s.btRoot == "" {
		s.btRoot = PanelRoot
	}
	if s.envRegistry == nil {
		s.envRegistry = UnwiredEnvRegistry{}
	}
	if s.pkg == nil {
		s.pkg = UnwiredPackageGateway{}
	}
	if s.siteRegistry == nil {
		s.siteRegistry = UnwiredSiteRegistry{}
	}
	if s.dbRegistry == nil {
		s.dbRegistry = UnwiredDBRegistry{}
	}
	if s.cronImporter == nil {
		s.cronImporter = UnwiredCronImporter{}
	}
	if s.fwImporter == nil {
		s.fwImporter = UnwiredFirewallImporter{}
	}
	if s.nodeAdopter == nil {
		s.nodeAdopter = UnwiredNodeAdopter{}
	}
	if s.crontab == nil {
		s.crontab = DefaultCrontabReader{}
	}
	if s.firewall == nil {
		s.firewall = DefaultFirewallBackendSource{}
	}
	if s.switchOps == nil {
		s.switchOps = defaultSwitchOps{sysd: s.sysd, fs: s.fs}
	}
	if s.providerTimeout <= 0 {
		s.providerTimeout = ProviderCallTimeout
	}
	if s.taskTimeout <= 0 {
		s.taskTimeout = TaskTimeout
	}
	if s.switchInstallTimeout <= 0 {
		s.switchInstallTimeout = SwitchInstallTimeout
	}
	return s
}

// SetSwitchOps 测试/装配期覆盖 SwitchOps。
func (s *Service) SetSwitchOps(ops SwitchOps) {
	if ops != nil {
		s.switchOps = ops
	}
}

// SetPlatform 覆盖平台事实（测试/装配期）。
func (s *Service) SetPlatform(p Platform) { s.platform = p }

// SetBTRoot 覆盖宝塔根目录（测试/装配期；默认 /www/server）。
func (s *Service) SetBTRoot(root string) {
	if root != "" {
		s.btRoot = root
	}
}

// btRootDir 返回宝塔根目录（默认 /www/server；测试可注入临时目录）。
func (s *Service) btRootDir() string { return s.btRoot }

// sanitizeErr 将提供方/适配器错误转为用户可读中文（不直出内部英文）；
// ErrProviderUnwired 等在完整装配下不应出现，未装配时的兜底提示仍给出
// 原因与出路（对应任务/项错误文本；任务级错误由调用方附加 MIG 码）。
func sanitizeErr(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, ErrProviderUnwired) {
		return "迁移提供方组件尚未装配，无法自动执行；请确认使用完整装配的面板或联系支持"
	}
	if errors.Is(err, ErrManualRequired) {
		return "需人工处理"
	}
	return sanitizeReason(err.Error())
}

// ---- 参数校验辅助 ----

// paramData 是 MIG_001 的 data 载荷（reason；可含 fields）。
type paramData struct {
	Reason string   `json:"reason"`
	Fields []string `json:"fields,omitempty"`
}

func invalidParam(reason string, fields ...string) *errcode.Error {
	return errcode.ErrMigInvalidParam.WithData(paramData{Reason: reason, Fields: fields})
}

// parsePositiveID 解析必填正整数 ID（空/非数字/越界 → MIG_001）。
func parsePositiveID(raw, field string, max int64) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, invalidParam(field+" 必填", field)
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v <= 0 || v > max {
		return 0, invalidParam(field+" 必须为正整数", field)
	}
	return v, nil
}

func validatePositiveID(v int64, field string) error {
	if v <= 0 || v > MaxTaskIDValue {
		return invalidParam(field+" 必须为正整数", field)
	}
	return nil
}

func requireSupportedPlatform(p Platform) error {
	if p.Supported() {
		return nil
	}
	reason := "需要 Linux 与 systemd 环境"
	switch {
	case p.GOOS != "linux":
		reason = "当前系统不是 Linux（" + p.GOOS + "），不支持宝塔迁移"
	case !p.Systemd:
		reason = "当前环境未检测到 systemd，不支持宝塔迁移"
	}
	return errcode.ErrMigUnsupportedPlatform.WithData(map[string]string{"reason": reason})
}

func (s *Service) checkPlatform() error { return requireSupportedPlatform(s.platform) }

// ---- 迁移预览（§4.2.4） ----

// PreviewList 实现 GET /migration/preview/list：实时只读扫描 + 判定 + 筛选。
func (s *Service) PreviewList(ctx context.Context, category, feasibility, processedRaw string) (*PreviewListData, error) {
	category = strings.TrimSpace(category)
	feasibility = strings.TrimSpace(feasibility)
	processedRaw = strings.TrimSpace(processedRaw)
	if category != "" && !containsStr(AllCategories, category) {
		return nil, invalidParam("category 取值非法", "category")
	}
	if feasibility != "" && !containsStr(AllFeasibilities, feasibility) {
		return nil, invalidParam("feasibility 取值非法", "feasibility")
	}
	var processedFilter *bool
	if processedRaw != "" {
		switch processedRaw {
		case "true":
			v := true
			processedFilter = &v
		case "false":
			v := false
			processedFilter = &v
		default:
			return nil, invalidParam("processed 只能为 true 或 false", "processed")
		}
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	sc, err := s.scanSource(ctx)
	if err != nil {
		return nil, errcode.ErrMigScanFailed.WithData(map[string]string{"reason": err.Error()})
	}
	return s.previewData(ctx, sc, category, feasibility, processedFilter)
}

func (s *Service) previewData(ctx context.Context, sc *scanResult, category, feasibility string, processed *bool) (*PreviewListData, error) {
	summary := summaryOf(sc.Items)
	filtered := make([]MigrationItem, 0, len(sc.Items))
	for _, it := range sc.Items {
		if category != "" && it.Category != category {
			continue
		}
		if feasibility != "" && it.Feasibility != feasibility {
			continue
		}
		if processed != nil && it.Processed != *processed {
			continue
		}
		filtered = append(filtered, it)
	}
	runningID, err := s.inFlightID(ctx)
	if err != nil {
		return nil, err
	}
	return &PreviewListData{
		SourceState:   sc.SourceState,
		Source:        sc.Source,
		Summary:       summary,
		Items:         filtered,
		Snapshots:     s.snapshotStats(),
		RunningTaskID: runningID,
		ScannedAt:     s.nowUTC().Format(time.RFC3339),
	}, nil
}

// PreviewDetail 实现 GET /migration/preview/detail。
func (s *Service) PreviewDetail(ctx context.Context, itemIDRaw string) (*PreviewDetailData, error) {
	itemID := strings.TrimSpace(itemIDRaw)
	if itemID == "" {
		return nil, invalidParam("itemId 必填", "itemId")
	}
	if len(itemID) > MaxItemIDLen {
		return nil, invalidParam("itemId 超过长度上限", "itemId")
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	sc, err := s.scanSource(ctx)
	if err != nil {
		return nil, errcode.ErrMigScanFailed.WithData(map[string]string{"reason": err.Error()})
	}
	for _, it := range sc.Items {
		if it.ItemID == itemID {
			runningID, ierr := s.inFlightID(ctx)
			if ierr != nil {
				return nil, ierr
			}
			return &PreviewDetailData{
				Item:          it,
				RunningTaskID: runningID,
				ScannedAt:     s.nowUTC().Format(time.RFC3339),
			}, nil
		}
	}
	return nil, errcode.ErrMigItemNotFound.WithData(map[string]string{"itemId": itemID})
}

// ScanSummary 是 CLI scan 的实现：只读扫描摘要（不落库）。
func (s *Service) ScanSummary(ctx context.Context) (*ScanSummaryData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	sc, err := s.scanSource(ctx)
	if err != nil {
		return nil, errcode.ErrMigScanFailed.WithData(map[string]string{"reason": err.Error()})
	}
	return &ScanSummaryData{
		SourceState: sc.SourceState,
		Source:      sc.Source,
		Summary:     summaryOf(sc.Items),
		ScannedAt:   s.nowUTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) inFlightID(ctx context.Context) (*int64, error) {
	t, err := s.store.Task().InFlight(ctx)
	if err != nil {
		return nil, fmt.Errorf("migration: in-flight: %w", err)
	}
	if t == nil {
		return nil, nil
	}
	id := t.ID
	return &id, nil
}

// ---- 任务台账（§4.1.4） ----

// TaskList 实现 GET /migration/task/list。
func (s *Service) TaskList(ctx context.Context, action, status, pageRaw, pageSizeRaw string) (*TaskListData, error) {
	action = strings.TrimSpace(action)
	status = strings.TrimSpace(status)
	if action != "" && !containsStr(AllActions, action) {
		return nil, invalidParam("action 取值非法", "action")
	}
	if status != "" && !containsStr(AllStatuses, status) {
		return nil, invalidParam("status 取值非法", "status")
	}
	page := 1
	if strings.TrimSpace(pageRaw) != "" {
		v, err := strconv.Atoi(strings.TrimSpace(pageRaw))
		if err != nil || v < 1 {
			return nil, invalidParam("page 必须为大于等于 1 的整数", "page")
		}
		page = v
	}
	pageSize := ListPageSizeDefault
	if strings.TrimSpace(pageSizeRaw) != "" {
		v, err := strconv.Atoi(strings.TrimSpace(pageSizeRaw))
		if err != nil || v < 1 || v > ListPageSizeMax {
			return nil, invalidParam("pageSize 必须为 1~100 的整数", "pageSize")
		}
		pageSize = v
	}
	tasks, total, err := s.store.Task().List(ctx, storemig.Filter{
		Action: action, Status: status, Limit: pageSize, Offset: (page - 1) * pageSize,
	})
	if err != nil {
		return nil, fmt.Errorf("migration: list tasks: %w", err)
	}
	items := make([]TaskSummary, 0, len(tasks))
	for _, t := range tasks {
		summary, serr := s.buildSummary(ctx, t)
		if serr != nil {
			return nil, serr
		}
		items = append(items, summary)
	}
	inFlight, err := s.inFlightID(ctx)
	if err != nil {
		return nil, err
	}
	return &TaskListData{
		Items:          items,
		Total:          total,
		Page:           page,
		PageSize:       pageSize,
		InFlightTaskID: inFlight,
		GeneratedAt:    s.nowUTC().Format(time.RFC3339),
	}, nil
}

// TaskDetail 实现 GET /migration/task/detail（taskId 为 query 原始字符串）。
func (s *Service) TaskDetail(ctx context.Context, taskIDRaw string) (*TaskDetail, error) {
	id, err := parsePositiveID(taskIDRaw, "taskId", MaxTaskIDValue)
	if err != nil {
		return nil, err
	}
	return s.TaskDetailByID(ctx, id)
}

// TaskDetailByID 按 id 读取任务详情（CLI/内部复用）。
func (s *Service) TaskDetailByID(ctx context.Context, taskID int64) (*TaskDetail, error) {
	t, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, storemig.ErrNotFound) {
			return nil, errcode.ErrMigTaskNotFound.WithData(map[string]any{"taskId": taskID})
		}
		return nil, fmt.Errorf("migration: get task: %w", err)
	}
	return s.detailOf(ctx, t)
}

func (s *Service) detailOf(ctx context.Context, t storemig.Task) (*TaskDetail, error) {
	summary, err := s.buildSummary(ctx, t)
	if err != nil {
		return nil, err
	}
	detail := &TaskDetail{
		TaskSummary: summary,
		OutputTail:  t.OutputTail,
		Items:       nonNilTaskItems(t.Items),
		ItemResults: nonNilItemResults(t.ItemResults),
	}
	if t.FailedStage != "" {
		detail.FailedStage = strPtr(t.FailedStage)
	}
	if t.Snapshot != nil {
		detail.Snapshot = &TaskSnapshot{
			Dir:        t.Snapshot.Dir,
			CreatedAt:  t.Snapshot.CreatedAt,
			TotalBytes: t.Snapshot.TotalBytes,
			FileCount:  len(t.Snapshot.Files),
		}
	}
	detail.CleanupManifest = t.CleanupManifest
	return detail, nil
}

func nonNilTaskItems(in []storemig.TaskItem) []TaskItem {
	if in == nil {
		return []TaskItem{}
	}
	return in
}

func nonNilItemResults(in []storemig.ItemResult) []TaskItemResult {
	if in == nil {
		return []TaskItemResult{}
	}
	return in
}

// buildSummary 构造任务列表/详情公共摘要与派生字段（计数 / followUp / rollbackable）。
func (s *Service) buildSummary(ctx context.Context, t storemig.Task) (TaskSummary, error) {
	strategy := plannedItemCount(t)
	succ, fail, skip, manual := resultCounts(t.ItemResults)
	itemCount := strategy
	if len(t.ItemResults) > 0 {
		itemCount = len(t.ItemResults)
	}
	sum := TaskSummary{
		ID:             t.ID,
		Action:         t.Action,
		Status:         t.Status,
		Source:         t.Source,
		RequestedBy:    t.RequestedBy,
		CreatedAt:      t.CreatedAt.UTC().Format(time.RFC3339),
		StartedAt:      timePtrRFC(t.StartedAt),
		FinishedAt:     timePtrRFC(t.FinishedAt),
		ItemCount:      itemCount,
		SucceededCount: succ,
		FailedCount:    fail,
		SkippedCount:   skip,
		ManualCount:    manual,
		RelatedTaskID:  t.RelatedTaskID,
		TargetService:  t.TargetService,
	}
	if t.Error != "" {
		sum.Error = strPtr(t.Error)
	}
	if fuAction := followUpAction(t.Action); fuAction != "" {
		fu, err := s.store.Task().FindFollowUp(ctx, t.ID, fuAction)
		if err != nil {
			return TaskSummary{}, fmt.Errorf("migration: find follow-up: %w", err)
		}
		if fu != nil {
			fuID := fu.ID
			sum.FollowUpTaskID = &fuID
			sum.FollowUpDone = fu.Status == StatusSucceeded
		}
	}
	sum.Rollbackable = s.rollbackable(t, sum.FollowUpDone)
	return sum, nil
}

// plannedItemCount 是终态未定格前的计划项数（switch 按分步；其余按 items）。
func plannedItemCount(t storemig.Task) int {
	switch t.Action {
	case ActionSwitchStandard:
		return len(SwitchSteps)
	case ActionSwitchStandardRollback:
		return len(switchRollbackSteps)
	}
	return len(t.Items)
}

func resultCounts(results []storemig.ItemResult) (succ, fail, skip, manual int) {
	for _, r := range results {
		switch r.Result {
		case ResultSucceeded:
			succ++
		case ResultFailed:
			fail++
		case ResultSkipped:
			skip++
		case ResultManual:
			manual++
		}
	}
	return
}

func (s *Service) rollbackable(t storemig.Task, followUpDone bool) bool {
	if followUpDone {
		return false
	}
	switch t.Action {
	case ActionApply:
		if t.Status != StatusSucceeded && t.Status != StatusPartial {
			return false
		}
		missing, mismatched := s.verifySnapshot(t.Snapshot)
		return len(missing) == 0 && len(mismatched) == 0
	case ActionSwitchStandard:
		return t.Status == StatusSucceeded && switchReversible(t)
	case ActionCleanup:
		return t.Status == StatusSucceeded || t.Status == StatusPartial
	}
	return false
}

// switchReversible 判断 switch_standard 任务是否存在不可自动回滚的变更（items
// detail 标记 irreversible=true，或 map_config 步骤记录不可逆原因）。
func switchReversible(t storemig.Task) bool {
	for _, it := range t.Items {
		if it.Detail != nil && strings.Contains(*it.Detail, "irreversible=true") {
			return false
		}
	}
	for _, r := range t.ItemResults {
		if r.Step != nil && *r.Step == "map_config" && r.Result == ResultFailed {
			return false
		}
	}
	return true
}

func timePtrRFC(t *time.Time) *string {
	if t == nil {
		return nil
	}
	v := t.UTC().Format(time.RFC3339)
	return &v
}

func containsStr(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// ---- 任务创建（同事务：互斥判定 + 任务落库 + started 审计，I-02） ----

type taskCreateSpec struct {
	Action        string
	TargetService *string
	RelatedTaskID *int64
	Items         []TaskItem
	AuditAction   string
	AuditDetail   func(taskID int64) map[string]any
	Pin           *taskPin
}

// createTask 统一任务创建编排：互斥校验（MIG_004）→ INSERT（pending）→ started
// 审计 同事务；失败整体回滚不占互斥；提交后 dispatch worker（异步或同步注入）。
func (s *Service) createTask(ctx context.Context, actor Actor, spec taskCreateSpec) (int64, error) {
	source := actor.Source
	if source != SourceWeb && source != SourceCLI {
		source = SourceWeb
	}
	actorName := strings.TrimSpace(actor.Name)
	if actorName == "" {
		actorName = "unknown"
	}
	now := s.nowUTC()
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("migration: create task tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	inflight, err := tx.Task().InFlight(ctx)
	if err != nil {
		return 0, fmt.Errorf("migration: in-flight check: %w", err)
	}
	if inflight != nil {
		return 0, errcode.ErrMigTaskInFlight.WithData(map[string]any{"taskId": inflight.ID})
	}
	id, err := tx.Task().Create(ctx, storemig.Task{
		Action:        spec.Action,
		Status:        StatusPending,
		Source:        source,
		RequestedBy:   actorName,
		TargetService: spec.TargetService,
		RelatedTaskID: spec.RelatedTaskID,
		Items:         spec.Items,
		CreatedAt:     now,
	})
	if err != nil {
		if errors.Is(err, storemig.ErrStateConflict) {
			// 唯一索引冲突（并发双开）：回查在途任务返回 MIG_004。
			if cur, ierr := tx.Task().InFlight(ctx); ierr == nil && cur != nil {
				return 0, errcode.ErrMigTaskInFlight.WithData(map[string]any{"taskId": cur.ID})
			}
			return 0, errcode.ErrMigTaskInFlight.WithData(map[string]any{"taskId": int64(0)})
		}
		return 0, fmt.Errorf("migration: create task: %w", err)
	}
	detail := map[string]any{}
	if spec.AuditDetail != nil {
		detail = spec.AuditDetail(id)
	}
	if err := tx.Audit().Append(ctx, audit.Entry{
		ActorName:  actorName,
		Category:   audit.CategoryChange,
		Action:     spec.AuditAction,
		ObjectType: audit.ObjectTypeMigrationTask,
		ObjectID:   strconv.FormatInt(id, 10),
		Detail:     detail,
		Result:     audit.ResultSuccess,
		Source:     source,
	}, now); err != nil {
		return 0, fmt.Errorf("migration: create task audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("migration: create task commit: %w", err)
	}
	if spec.Pin != nil {
		s.pins.Store(id, *spec.Pin)
	}
	s.dispatchWorker(id)
	return id, nil
}

func (s *Service) loadPin(taskID int64) taskPin {
	v, ok := s.pins.LoadAndDelete(taskID)
	if !ok {
		return taskPin{}
	}
	if p, ok := v.(taskPin); ok {
		return p
	}
	return taskPin{}
}

// ---- 迁移执行（apply）与回滚（rollback） ----

// TaskApply 实现 POST /migration/task/apply。
func (s *Service) TaskApply(ctx context.Context, actor Actor, req ApplyRequest) (*TaskCreated, error) {
	if len(req.Items) == 0 {
		return nil, invalidParam("items 不能为空", "items")
	}
	if len(req.Items) > MaxItemsPerTask {
		return nil, invalidParam(fmt.Sprintf("items 数量超过上限 %d", MaxItemsPerTask), "items")
	}
	rawIDs := make([]string, 0, len(req.Items))
	seen := map[string]bool{}
	for _, raw := range req.Items {
		id := strings.TrimSpace(raw)
		if id == "" || len(id) > MaxItemIDLen {
			return nil, invalidParam("items 含非法迁移项标识", "items")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		rawIDs = append(rawIDs, id)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if err := s.rejectIfInFlight(ctx); err != nil {
		return nil, err
	}
	sc, err := s.scanSource(ctx)
	if err != nil {
		return nil, errcode.ErrMigScanFailed.WithData(map[string]string{"reason": err.Error()})
	}
	byID := make(map[string]MigrationItem, len(sc.Items))
	for _, it := range sc.Items {
		byID[it.ItemID] = it
	}
	invalid := make([]SelectionItemRef, 0)
	selected := make([]MigrationItem, 0, len(rawIDs))
	for _, id := range rawIDs {
		it, ok := byID[id]
		if !ok {
			invalid = append(invalid, SelectionItemRef{ItemID: id, Reason: "not_found"})
			continue
		}
		feas := it.Feasibility
		switch {
		case it.Processed:
			invalid = append(invalid, SelectionItemRef{ItemID: id, Reason: "processed", Feasibility: &feas})
		case it.Feasibility == FeasibilityManual:
			invalid = append(invalid, SelectionItemRef{ItemID: id, Reason: "manual", Feasibility: &feas})
		case it.Feasibility == FeasibilityUnmigratable:
			invalid = append(invalid, SelectionItemRef{ItemID: id, Reason: "unmigratable", Feasibility: &feas})
		case it.Feasibility != FeasibilityMigratable:
			invalid = append(invalid, SelectionItemRef{ItemID: id, Reason: "manual", Feasibility: &feas})
		default:
			selected = append(selected, it)
		}
	}
	if len(invalid) > 0 {
		return nil, errcode.ErrMigInvalidSelection.WithData(map[string]any{"items": invalid})
	}
	items := make([]TaskItem, 0, len(selected))
	for _, it := range selected {
		items = append(items, snapshotItemOf(it))
	}
	prune := req.PruneOldSnapshots
	id, err := s.createTask(ctx, actor, taskCreateSpec{
		Action:      ActionApply,
		Items:       items,
		AuditAction: audit.ActionMigrationApplyStarted,
		AuditDetail: func(taskID int64) map[string]any {
			return map[string]any{
				"taskId": taskID, "action": ActionApply,
				"itemCount": len(items), "pruneOldSnapshots": prune,
			}
		},
		Pin: &taskPin{PruneOldSnapshots: prune},
	})
	if err != nil {
		return nil, err
	}
	return &TaskCreated{TaskID: id, Status: StatusPending}, nil
}

// snapshotItemOf 将扫描投影项转为任务 items 快照（api §4.1.1 items[]）。
func snapshotItemOf(it MigrationItem) TaskItem {
	category := it.Category
	kind := it.Kind
	itemID := it.ItemID
	return TaskItem{
		ItemID:     &itemID,
		Category:   &category,
		Kind:       &kind,
		Name:       it.Name,
		SourcePath: copyStrPtr(it.SourcePath),
	}
}

func copyStrPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func (s *Service) rejectIfInFlight(ctx context.Context) error {
	inflight, err := s.store.Task().InFlight(ctx)
	if err != nil {
		return fmt.Errorf("migration: in-flight: %w", err)
	}
	if inflight != nil {
		return errcode.ErrMigTaskInFlight.WithData(map[string]any{"taskId": inflight.ID})
	}
	return nil
}

// TaskRollback 实现 POST /migration/task/rollback。
func (s *Service) TaskRollback(ctx context.Context, actor Actor, taskID int64) (*FollowUpCreated, error) {
	if err := validatePositiveID(taskID, "taskId"); err != nil {
		return nil, err
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if err := s.rejectIfInFlight(ctx); err != nil {
		return nil, err
	}
	src, err := s.store.Task().GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, storemig.ErrNotFound) {
			return nil, errcode.ErrMigTaskNotFound.WithData(map[string]any{"taskId": taskID})
		}
		return nil, fmt.Errorf("migration: get source task: %w", err)
	}
	if src.Action != ActionApply {
		return nil, errcode.ErrMigTaskStateConflict.WithData(map[string]string{"reason": "仅 apply 任务支持回滚"})
	}
	if src.Status != StatusSucceeded && src.Status != StatusPartial {
		return nil, errcode.ErrMigTaskStateConflict.WithData(map[string]string{"reason": "仅成功或部分成功的任务支持回滚"})
	}
	fu, err := s.store.Task().FindFollowUp(ctx, src.ID, ActionRollback)
	if err != nil {
		return nil, fmt.Errorf("migration: find rollback follow-up: %w", err)
	}
	if fu != nil && fu.Status == StatusSucceeded {
		return nil, errcode.ErrMigTaskStateConflict.WithData(map[string]any{
			"reason": "该任务已成功回滚", "rollbackTaskId": fu.ID,
		})
	}
	missing, mismatched := s.verifySnapshot(src.Snapshot)
	if len(missing) > 0 || len(mismatched) > 0 {
		all := append(append([]string{}, missing...), mismatched...)
		reason := "快照备份文件缺失"
		if len(mismatched) > 0 {
			reason = "快照备份文件摘要与记录不符"
		}
		return nil, errcode.ErrMigSnapshotMissing.WithData(map[string]any{
			"reason": reason, "missingFiles": all,
		})
	}
	items := make([]TaskItem, 0, len(src.Items))
	for _, it := range src.Items {
		items = append(items, cloneTaskItem(it))
	}
	srcID := src.ID
	newID, err := s.createTask(ctx, actor, taskCreateSpec{
		Action:        ActionRollback,
		RelatedTaskID: &srcID,
		Items:         items,
		AuditAction:   audit.ActionMigrationRollbackStarted,
		AuditDetail: func(taskID int64) map[string]any {
			return map[string]any{
				"taskId": taskID, "action": ActionRollback,
				"sourceTaskId": src.ID, "itemCount": len(items),
			}
		},
	})
	if err != nil {
		return nil, err
	}
	return &FollowUpCreated{TaskID: newID, SourceTaskID: src.ID, Status: StatusPending}, nil
}

func cloneTaskItem(it TaskItem) TaskItem {
	out := it
	out.ItemID = copyStrPtr(it.ItemID)
	out.Category = copyStrPtr(it.Category)
	out.Kind = copyStrPtr(it.Kind)
	out.SourcePath = copyStrPtr(it.SourcePath)
	out.Service = copyStrPtr(it.Service)
	out.FromVersion = copyStrPtr(it.FromVersion)
	out.TargetVersion = copyStrPtr(it.TargetVersion)
	out.Detail = copyStrPtr(it.Detail)
	return out
}

// ---- 审计辅助（终态审计同事务写入） ----

// finishedAuditAction 返回任务动作对应的 finished 审计动作码。
func finishedAuditAction(action string) string {
	switch action {
	case ActionApply:
		return audit.ActionMigrationApplyFinished
	case ActionRollback:
		return audit.ActionMigrationRollbackFinished
	case ActionSwitchStandard:
		return audit.ActionMigrationSwitchFinished
	case ActionSwitchStandardRollback:
		return audit.ActionMigrationSwitchRollbackFinished
	case ActionCleanup:
		return audit.ActionMigrationCleanupFinished
	case ActionCleanupRestore:
		return audit.ActionMigrationCleanupRestoreFinished
	}
	return ""
}

// finishedAuditDetail 构造 finished 审计 detail（脱敏白名单；不含 reason 明细与凭据）。
func finishedAuditDetail(t storemig.Task, status, failedStage string, autoRolledBack bool, errorCode string) map[string]any {
	succ, fail, skip, manual := resultCounts(t.ItemResults)
	m := map[string]any{
		"taskId": t.ID, "action": t.Action, "status": status,
	}
	switch t.Action {
	case ActionApply, ActionRollback:
		items := len(t.Items)
		if len(t.ItemResults) > 0 {
			items = len(t.ItemResults)
		}
		m["itemCount"] = items
		m["succeededCount"] = succ
		m["failedCount"] = fail
		m["skippedCount"] = skip
		m["manualCount"] = manual
	case ActionCleanup, ActionCleanupRestore:
		items := len(t.Items)
		if len(t.ItemResults) > 0 {
			items = len(t.ItemResults)
		}
		m["itemCount"] = items
		m["succeededCount"] = succ
		m["failedCount"] = fail
		m["skippedCount"] = skip
	case ActionSwitchStandard:
		m["service"] = derefStr(t.TargetService)
		m["failedStage"] = failedStage
		m["autoRolledBack"] = autoRolledBack
	case ActionSwitchStandardRollback:
		m["service"] = derefStr(t.TargetService)
		m["failedStage"] = failedStage
	}
	if errorCode != "" {
		m["errorCode"] = errorCode
	}
	return m
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// recoverAuditEntry 构造重启恢复的 finished 审计条目（沿用任务 source）。
func recoverAuditEntry(t storemig.Task) audit.Entry {
	action := finishedAuditAction(t.Action)
	source := t.Source
	if source != SourceWeb && source != SourceCLI {
		source = SourceWeb
	}
	return audit.Entry{
		ActorName:  t.RequestedBy,
		Category:   audit.CategoryChange,
		Action:     action,
		ObjectType: audit.ObjectTypeMigrationTask,
		ObjectID:   strconv.FormatInt(t.ID, 10),
		Detail:     finishedAuditDetail(t, StatusFailed, FailedStageInterrupted, false, ""),
		Result:     audit.ResultFailure,
		Source:     source,
	}
}

// RecoverInFlight 启动恢复（D-03/D-04；SQL#8）：running 孤儿任务置 failed
// （failed_stage=interrupted、error=面板重启中断）并同事务写 finished 审计；
// 同时终态化遗留 pending 任务（防全机互斥死锁，沿 env-mgmt A-P45 先例）。
func (s *Service) RecoverInFlight(ctx context.Context) {
	const reason = InterruptedError
	now := s.nowUTC()
	recoverStatus := func(status string) {
		tasks, err := s.store.Task().ListByStatus(ctx, status)
		if err != nil {
			slog.ErrorContext(ctx, "migration: recover list", "status", status, "err", err)
			return
		}
		for _, t := range tasks {
			tx, terr := s.store.BeginTx(ctx)
			if terr != nil {
				slog.ErrorContext(ctx, "migration: recover tx", "task", t.ID, "err", terr)
				continue
			}
			var rerr error
			if status == StatusRunning {
				rerr = tx.Task().RecoverOne(ctx, t.ID, now, reason)
			} else {
				rerr = tx.Task().RecoverPendingOne(ctx, t.ID, now, reason)
			}
			if rerr != nil && !errors.Is(rerr, storemig.ErrStateConflict) {
				_ = tx.Rollback()
				slog.ErrorContext(ctx, "migration: recover task", "task", t.ID, "err", rerr)
				continue
			}
			if rerr == nil {
				if aerr := tx.Audit().Append(ctx, recoverAuditEntry(t), now); aerr != nil {
					_ = tx.Rollback()
					slog.ErrorContext(ctx, "migration: recover audit", "task", t.ID, "err", aerr)
					continue
				}
			}
			if cerr := tx.Commit(); cerr != nil {
				slog.ErrorContext(ctx, "migration: recover commit", "task", t.ID, "err", cerr)
				continue
			}
			slog.WarnContext(ctx, "migration: recovered in-flight task after restart", "task", t.ID, "was", status)
		}
	}
	recoverStatus(StatusRunning)
	recoverStatus(StatusPending)
}
