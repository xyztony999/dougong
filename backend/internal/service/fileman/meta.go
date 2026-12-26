package fileman

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// Chmod POST /files/entry/chmod（admin+CSRF）：mode ∈ 0~0777 八进制串
// （FILE_015）；recursive 缺省 false 仅目标自身（D-06 原行为）；true 时
// 递归作用目录内全部内容（v1.1 D-17：仅目录 FILE_001 field=recursive →
// 清点上限预检 FILE_011 零变更拒绝 → 先目标自身后子项 → 符号链接跳过 →
// 部分失败如实汇总不回滚；文件与子目录同一 mode 值）。
func (s *Service) Chmod(ctx context.Context, actor *authsvc.Identity, path, mode string, recursive bool) (*ChmodData, error) {
	action := ActionFileChmod
	fail := func(err error) error {
		if isScopeReject(err) {
			return err
		}
		s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeFileEntry,
			path, audit.ResultFailure, detailError(err))
		return err
	}
	if !validModeString(mode) {
		return nil, fail(errcode.ErrFileInvalidPermission)
	}
	norm := normalizeMode(mode)
	real, err := s.guard.Resolve(path)
	if err != nil {
		return nil, fail(s.mapResolveErr(err, errcode.ErrFileEntryNotFound))
	}
	data := &ChmodData{Path: real, Mode: norm, AppliedCount: 1}
	if !recursive { // 缺省行为与 v1.0 一致（响应形状统一，additive 字段补零值）
		if err := s.gw.Chmod(ctx, real, norm); err != nil {
			return nil, fail(s.mapFSErr(err))
		}
		s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeFileEntry,
			real, audit.ResultSuccess, map[string]any{"mode": norm, "recursive": false,
				"appliedCount": 1, "skippedCount": 0, "failedCount": 0})
		return data, nil
	}
	// ① 仅目录可递归（D-17①：目标真实路径非目录 → FILE_001 field=recursive）。
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		return nil, fail(s.mapFSErr(err))
	}
	if snap.EntryType != TypeDirectory {
		return nil, fail(errcode.ErrFileInvalidPath.WithFields(errcode.Field(
			"recursive", "只有目录可以应用到目录内全部内容",
			"Recursive apply is only allowed on directories")))
	}
	// ② 先清点后执行（D-17②：超上限 FILE_011 零变更整体拒绝，建议分目录操作）。
	count, err := s.gw.CountTree(ctx, real)
	if err != nil {
		return nil, fail(s.mapFSErr(err))
	}
	if count > s.chmodRecursiveLimit {
		return nil, fail(errcode.ErrFileTooLarge.WithData(ReasonData{Reason: i18n.T(ctx,
			fmt.Sprintf("目录内条目数 %d 超过单次可应用上限 %d，请分目录操作", count, s.chmodRecursiveLimit),
			fmt.Sprintf("Directory has %d entries, exceeding the per-apply limit of %d; apply per subdirectory", count, s.chmodRecursiveLimit))}))
	}
	// ③④⑤ 先目标目录自身（失败 FILE_013 零子项变更），再子项逐项汇总。
	res, err := s.gw.ChmodTree(ctx, real, norm)
	if err != nil {
		return nil, fail(s.mapFSErr(err))
	}
	data.Recursive = true
	data.AppliedCount = res.Applied
	data.SkippedCount = res.Skipped
	data.FailedCount = res.Failed
	data.Failures = res.Failures // gateway 已按明细上限截断
	// ⑥ 审计（D-09 非同事务口径；failedCount>0 仍为成功路径——部分生效如实汇总）。
	s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeFileEntry,
		real, audit.ResultSuccess, map[string]any{"mode": norm, "recursive": true,
			"appliedCount": res.Applied, "skippedCount": res.Skipped, "failedCount": res.Failed})
	return data, nil
}

// Chown POST /files/entry/chown（admin+CSRF）：ownerUser/ownerGroup 至少一项；
// 候选实况存在校验（FILE_015，D-14 实时读取）；仅目标自身（D-06）。
func (s *Service) Chown(ctx context.Context, actor *authsvc.Identity,
	path, ownerUser, ownerGroup string) (*ChownData, error) {
	action := ActionFileChown
	fail := func(err error) error {
		if isScopeReject(err) {
			return err
		}
		s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeFileEntry,
			path, audit.ResultFailure, detailError(err))
		return err
	}
	if ownerUser == "" && ownerGroup == "" { // 至少一项（§4.2.4）
		return nil, fail(errcode.ErrFileInvalidPermission)
	}
	real, err := s.guard.Resolve(path)
	if err != nil {
		return nil, fail(s.mapResolveErr(err, errcode.ErrFileEntryNotFound))
	}
	// 候选实况校验 + uid/gid 解析（D-14：实时读取无缓存，单一校验通道）。
	accounts, err := s.gw.ListSystemAccounts(ctx)
	if err != nil {
		return nil, fail(s.mapFSErr(err))
	}
	uid, gid := -1, -1 // -1 = 不变（gateway 契约）
	for _, u := range accounts.Users {
		if ownerUser != "" && u.Name == ownerUser {
			uid = u.UID
			break
		}
	}
	for _, g := range accounts.Groups {
		if ownerGroup != "" && g.Name == ownerGroup {
			gid = g.GID
			break
		}
	}
	if (ownerUser != "" && uid < 0) || (ownerGroup != "" && gid < 0) {
		return nil, fail(errcode.ErrFileInvalidPermission) // 候选不存在（FILE_015）
	}
	if err := s.gw.Chown(ctx, real, uid, gid); err != nil {
		return nil, fail(s.mapFSErr(err))
	}
	// 响应携带修改后实况（未变更项取当前快照值）。
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		snap = EntrySnapshot{}
	}
	user, group := ownerUser, ownerGroup
	if user == "" {
		user = snap.OwnerUser
	}
	if group == "" {
		group = snap.OwnerGroup
	}
	s.auditAction(ctx, actor, audit.CategoryChange, action, ObjectTypeFileEntry,
		real, audit.ResultSuccess, map[string]any{"ownerUser": user, "ownerGroup": group})
	return &ChownData{Path: real, OwnerUser: user, OwnerGroup: group}, nil
}

// SystemAccounts GET /files/system-accounts/list（admin）：实时读取系统用户
// 与组清单（D-14；仅 name/uid、name/gid 下发——载荷考虑）。查看类不审计。
func (s *Service) SystemAccounts(ctx context.Context) (*SystemAccountsData, error) {
	accounts, err := s.gw.ListSystemAccounts(ctx)
	if err != nil {
		return nil, s.mapFSErr(err)
	}
	return &SystemAccountsData{Users: accounts.Users, Groups: accounts.Groups}, nil
}

// validModeString 校验八进制权限位形态：0?[0-7]{3} 且值 ≤ 0777（FILE_015）。
func validModeString(mode string) bool {
	if len(mode) != 3 && len(mode) != 4 {
		return false
	}
	if len(mode) == 4 && mode[0] != '0' {
		return false
	}
	digits := mode
	if len(mode) == 4 {
		digits = mode[1:]
	}
	for _, r := range digits {
		if r < '0' || r > '7' {
			return false
		}
	}
	v, err := strconv.ParseUint(digits, 8, 32)
	if err != nil {
		return false
	}
	return v <= 0o777
}

// normalizeMode 归一为四位八进制形态（如 "0644"）。
func normalizeMode(mode string) string {
	if len(mode) == 3 {
		return "0" + mode
	}
	return strings.TrimSpace(mode)
}
