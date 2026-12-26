package cronback

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/cronx"
)

// migration_ohs.go 实现 migration 跨模块契约登记（api-cron-backup.md 增量
// v2.6）：计划任务接管登记/导入 OHS（B.2-5）：
//   - adopt_existing：root crontab 既有宝塔条目补全迁移来源标注（写入纯注释行
//     `# dugong: migration:bt:<signature>`，不改变 cron_source=existing、不重复
//     写任务行）；移除时仅撤销该标注行；
//   - import_panel_task：面板内未落 crontab 任务按等价命令经既有创建通道导入
//     （cronx.Upsert，cron_source=panel，备注承载迁移来源）；移除时删除本次
//     创建的条目。
//
// 幂等按任务签名（表达式 + 命令）；零 DDL / 零迁移 / 零新枚举（cron_source
// 仍为 panel / existing）。

const cronMigrationAnnotationPrefix = "# dugong: migration:bt:"

// BtCronImport 是计划任务接管/导入载荷（B.2-5）。
type BtCronImport struct {
	Mode               string `json:"mode"`
	Name               string `json:"name"`
	Expr               string `json:"expr"`
	Command            string `json:"command"`
	Remark             string `json:"remark"`
	Signature          string `json:"signature"`
	DependsOnPanelPath bool   `json:"dependsOnPanelPath"`
}

// CronImportResult 是计划任务导入结果（Result 取值同 migration_item_result）。
type CronImportResult struct {
	ItemID        string `json:"itemId"`
	Result        string `json:"result"`
	TaskSignature string `json:"taskSignature"`
	Reason        string `json:"reason"`
}

const (
	cronImportResultSucceeded = "succeeded"
	cronImportResultSkipped   = "skipped"
	cronImportResultManual    = "manual"
	cronImportResultFailed    = "failed"
)

func splitTabLines(raw string) []string {
	if raw == "" {
		return nil
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.TrimSuffix(raw, "\n")
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func joinTabLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// findTabLineIndex 定位与 expr+command 匹配的任务行（规范化后按 jobKey 比对）。
func findTabLineIndex(lines []string, jobKey string) int {
	for i, line := range lines {
		expr, command, ok := cronx.SplitJobLine(line)
		if !ok {
			continue
		}
		if cronx.MakeJobKey(expr, command) == jobKey {
			return i
		}
	}
	return -1
}

func annotationLine(signature, name string) string {
	line := cronMigrationAnnotationPrefix + signature
	if n := strings.TrimSpace(name); n != "" {
		n = strings.ReplaceAll(strings.ReplaceAll(n, "\r", " "), "\n", " ")
		line += " name=" + n
	}
	return line
}

func hasAnnotation(lines []string, signature string) bool {
	prefix := cronMigrationAnnotationPrefix + signature
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == prefix || strings.HasPrefix(trimmed, prefix+" ") {
			return true
		}
	}
	return false
}

func removeAnnotation(lines []string, signature string) ([]string, bool) {
	prefix := cronMigrationAnnotationPrefix + signature
	out := make([]string, 0, len(lines))
	removed := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == prefix || strings.HasPrefix(trimmed, prefix+" ") {
			removed = true
			continue
		}
		out = append(out, line)
	}
	return out, removed
}

// ImportBtCronJobs 实现 B.2-5：逐项接管/导入并回传逐项结果。
func (s *Service) ImportBtCronJobs(ctx context.Context, jobs []BtCronImport) ([]CronImportResult, error) {
	if cerr := ctx.Err(); cerr != nil {
		return nil, cerr
	}
	results := make([]CronImportResult, 0, len(jobs))
	for _, job := range jobs {
		results = append(results, s.importOneBtCronJob(ctx, job))
	}
	return results, nil
}

func (s *Service) importOneBtCronJob(ctx context.Context, job BtCronImport) CronImportResult {
	base := CronImportResult{ItemID: job.Signature}
	mode := strings.TrimSpace(job.Mode)
	expr := NormalizeCronExpr(job.Expr)
	command := strings.TrimSpace(job.Command)
	jobKey := cronx.MakeJobKey(expr, command)
	if job.Signature == "" {
		job.Signature = jobKey
		base.ItemID = jobKey
	}

	raw, err := s.tab.ReadRaw(ctx)
	if err != nil {
		return CronImportResult{ItemID: base.ItemID, Result: cronImportResultFailed, Reason: "读取 root crontab 失败"}
	}
	lines := splitTabLines(raw)

	switch mode {
	case "adopt_existing":
		idx := findTabLineIndex(lines, jobKey)
		if idx < 0 {
			return CronImportResult{
				ItemID: base.ItemID, Result: cronImportResultManual,
				TaskSignature: job.Signature,
				Reason:        "未在 root crontab 中找到对应条目，需人工确认后处理",
			}
		}
		if hasAnnotation(lines, job.Signature) {
			return CronImportResult{
				ItemID: base.ItemID, Result: cronImportResultSkipped,
				TaskSignature: job.Signature, Reason: "该条目已标记迁移来源，跳过重复登记",
			}
		}
		out := make([]string, 0, len(lines)+1)
		out = append(out, lines[:idx]...)
		out = append(out, annotationLine(job.Signature, job.Name))
		out = append(out, lines[idx:]...)
		if werr := s.tab.WriteRaw(ctx, joinTabLines(out)); werr != nil {
			return CronImportResult{
				ItemID: base.ItemID, Result: cronImportResultFailed,
				TaskSignature: job.Signature,
				Reason:        "写入 crontab 来源标注失败，请确认 root 写权限后重试",
			}
		}
		return CronImportResult{
			ItemID: base.ItemID, Result: cronImportResultSucceeded,
			TaskSignature: job.Signature,
		}

	case "import_panel_task":
		if strings.TrimSpace(job.Command) == "" {
			return CronImportResult{ItemID: base.ItemID, Result: cronImportResultManual, Reason: "计划任务命令为空，需人工确认"}
		}
		if _, ec := validateCronJobInput(ctx, job.Expr, job.Command); ec != nil {
			return CronImportResult{
				ItemID: base.ItemID, Result: cronImportResultManual,
				Reason: "计划任务表达式无法自动解析，需人工确认",
			}
		}
		if findTabLineIndex(lines, jobKey) >= 0 {
			return CronImportResult{
				ItemID: base.ItemID, Result: cronImportResultSkipped,
				TaskSignature: jobKey, Reason: "crontab 已存在等价条目，跳过重复导入",
			}
		}
		remark := strings.TrimSpace(job.Remark)
		if remark == "" {
			remark = "迁移自宝塔：" + strings.TrimSpace(job.Name)
		}
		if job.DependsOnPanelPath {
			remark += "（依赖宝塔路径，请迁移后确认）"
		}
		key, uerr := s.tab.Upsert(ctx, "", cronx.JobInput{Expr: expr, Command: command, Remark: &remark})
		if uerr != nil {
			return CronImportResult{
				ItemID: base.ItemID, Result: cronImportResultFailed,
				TaskSignature: jobKey,
				Reason:        "导入计划任务到 crontab 失败，请确认 root 写权限后重试",
			}
		}
		return CronImportResult{
			ItemID: base.ItemID, Result: cronImportResultSucceeded,
			TaskSignature: key,
		}
	default:
		return CronImportResult{
			ItemID: base.ItemID, Result: cronImportResultManual,
			Reason: "未知的计划任务接管模式，需人工确认",
		}
	}
}

// RemoveImportedCronJob 撤销本次导入：面板导入的条目删除；既有条目仅撤销来源
// 标注（不删原条目）；未找到视为已撤销（幂等）。
func (s *Service) RemoveImportedCronJob(ctx context.Context, signature string) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	sig := strings.TrimSpace(signature)
	if sig == "" {
		return errors.New("撤销计划任务导入缺少签名")
	}
	// ① 本次面板导入创建的条目：按 jobKey 删除（含 managed/remark 标记行）。
	if derr := s.tab.Delete(ctx, sig); derr == nil {
		return nil
	} else if !errors.Is(derr, cronx.ErrJobNotFound) {
		return fmt.Errorf("撤销导入的计划任务失败: %w", derr)
	}
	// ② 既有宝塔条目：仅移除来源标注注释行，原任务行保持不动。
	raw, err := s.tab.ReadRaw(ctx)
	if err != nil {
		return fmt.Errorf("读取 root crontab 失败: %w", err)
	}
	lines := splitTabLines(raw)
	out, removed := removeAnnotation(lines, sig)
	if !removed {
		return nil
	}
	if werr := s.tab.WriteRaw(ctx, joinTabLines(out)); werr != nil {
		return fmt.Errorf("撤销计划任务来源标注失败: %w", werr)
	}
	return nil
}

// 编译期断言：Service 实现迁移侧消费契约（B.2-5）。
var _ interface {
	ImportBtCronJobs(ctx context.Context, jobs []BtCronImport) ([]CronImportResult, error)
	RemoveImportedCronJob(ctx context.Context, signature string) error
} = (*Service)(nil)
