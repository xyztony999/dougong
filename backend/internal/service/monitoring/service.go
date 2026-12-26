package monitoring

import (
	"context"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/notifyx"
	"github.com/dougong/dougong/backend/internal/errcode"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

// Service 是系统监控只读查询门面（api §4.1.4/§4.2.4 四接口的业务承载）：
// 快照/TOP 同源于实时层最新槽位（一次内存读），history 只读环形缓冲投影；
// 参数枚举校验统一收敛于此（ParamsGuard 职责，MON_001~003 映射，R-14）。
// v1.3 起携带用户偏好仓库（概览布局 GET/PUT；nil 仅存在于未装配的测试构造）。
// v0.8：prefs 若是带数据库的 PrefRepo，同时接上告警规则仓库和审计（main 不用改）。
type Service struct {
	buf     *MetricsBuffer
	prefs   PrefStore
	rules   AlertRuleStore
	audit   AuditRecorder
	signals ProcessSignaler
	engine  *alertEngine

	// v1.5（ADR-034 / ADR-036）：历史落库、通知渠道与发送记录、进程优先级。
	now            func() time.Time // 时钟注入（测试确定性；nil=time.Now）
	history        *storemon.HistoryRepo
	notifyChannels *storemon.NotifyChannelRepo
	notifyLogs     *storemon.NotifyLogRepo
	notifier       notifyx.Notifier
	vault          *notifyVault
	dataDir        string // 面板数据目录（通知机密密钥文件 monitoring-notify.key 所在）
	writeQ         chan MinuteEntry
	notifyQ        chan notifyJob
	notifyRetry    []time.Duration // 事件×渠道重试间隔（默认 5s / 30s，D-16）
	notifyTimeout  time.Duration   // 单次发送超时（默认 10s，D-16）
	priority       ProcessPrioritySetter
}

// NewService 构造监控服务（缓冲随服务创建；采集链路由 main 经 NewCollector
// 单独编排启动）。布局偏好与告警规则仓库未注入——需要时用 NewServiceWithPrefs。
func NewService() *Service {
	s := &Service{
		buf:           NewMetricsBuffer(),
		signals:       gopsutilSignaler{},
		engine:        newAlertEngine(),
		notifier:      notifyx.New(),
		writeQ:        make(chan MinuteEntry, 8),
		notifyQ:       make(chan notifyJob, 64),
		notifyRetry:   []time.Duration{5 * time.Second, 30 * time.Second},
		notifyTimeout: notifyx.SendTimeout,
		priority:      osPrioritySetter{},
	}
	s.engine.onEvent = s.onAlertEvents
	return s
}

// NewServiceWithPrefs 构造监控服务并注入用户偏好仓库（main 装配；迁移 028）。
// 偏好仓库若暴露告警表与数据库（store/monitoring.PrefRepo），一并接上规则与审计。
func NewServiceWithPrefs(prefs PrefStore) *Service {
	s := NewService()
	s.prefs = prefs
	s.attachAlertStore(prefs)
	return s
}

// Buffer 暴露进程内缓冲（api §4.1.5 MetricsBuffer 契约）：采集链路单写者写入，
// 查询侧只读；测试经此注入确定性数据。
func (s *Service) Buffer() *MetricsBuffer { return s.buf }

// Snapshot 返回实时快照（GET /monitoring/metrics/snapshot）：启动后首轮采样
// 未完成 → MON_004；单指标失败字段 null + degraded=true（D-08）。
func (s *Service) Snapshot(ctx context.Context) (*SnapshotData, error) {
	smp, ok := s.buf.Latest()
	if !ok {
		return nil, errcode.ErrMonitoringNoData
	}
	return snapshotFromSample(&smp), nil
}

// History 返回趋势序列（GET /monitoring/metrics/history）：窗口 × 维度 × 口径
// 校验（MON_001~003）后读缓冲投影（v1.5 起委托 QueryHistory：短窗口缓冲优先 +
// 落库回落，长窗口读落库降采样）；窗口内无任何数据返回空 series + startTime
// null + code=0（D-07，非错误流）。
func (s *Service) History(ctx context.Context, window, dimension, scope string) (*HistoryData, error) {
	return s.QueryHistory(ctx, HistoryParams{Window: window, Dimension: dimension, Scope: scope})
}

// TopProcesses 返回 TOP 进程清单（GET /monitoring/processes/top）：无采样或本轮
// TOP 采集失败 → MON_004（进程维度无部分成功语义，区别于指标降级）。
func (s *Service) TopProcesses(ctx context.Context) (*TopData, error) {
	smp, ok := s.buf.Latest()
	if !ok || !smp.ProcessesOK {
		return nil, errcode.ErrMonitoringNoData
	}
	return &TopData{TS: formatTS(smp.TS), Processes: smp.Processes}, nil
}

// SystemInfo 返回系统信息（GET /monitoring/system/info）：每次实时读取，全部
// 字段失败仍 code=0 + errors 全量清单（§4.2.4，读取行为不视为服务错误）。
func (s *Service) SystemInfo(ctx context.Context) (*SystemInfoData, error) {
	data := readSystemInfo(ctx)
	return &data, nil
}

// snapshotFromSample 由实时层采样组装快照 DTO（字段一一映射，无增删）。
// processes 采集失败（null）本身即降级态——degraded 不变式在此自持有
// （不依赖采集侧置位约定，D-08）。
func snapshotFromSample(s *Sample) *SnapshotData {
	d := &SnapshotData{
		TS:       formatTS(s.TS),
		Degraded: s.Degraded || !s.ProcessesOK,
		CPU: CPUSnapshot{
			TotalPercent: s.CPUTotal,
			PerCore:      s.CPUPerCore,
		},
		Memory: MemorySnapshot{
			UsedBytes:   s.MemUsedBytes,
			TotalBytes:  s.MemTotalBytes,
			UsedPercent: s.MemUsedPercent,
		},
		Disk: DiskSnapshot{
			Capacity:   s.DiskCapacity,
			IOReadBps:  s.DiskIOReadBps,
			IOWriteBps: s.DiskIOWriteBps,
		},
		Net: NetSnapshot{
			UpBps:      s.NetUpBps,
			DownBps:    s.NetDownBps,
			Interfaces: s.NetInterfaces, // nil=整轮网络采集失败；[]=无可列示网卡（4.1.4 v1.1）
		},
		Load: LoadSnapshot{
			L1:  s.Load1,
			L5:  s.Load5,
			L15: s.Load15,
		},
	}
	if s.ProcessesOK {
		d.Processes = s.Processes
	} // 失败保持 nil → JSON null（D-08）
	return d
}
