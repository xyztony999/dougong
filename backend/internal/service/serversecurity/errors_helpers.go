package serversecurity

import "github.com/dougong/dougong/backend/internal/errcode"

// errors_helpers.go 集中 SEC_ 错误码的 data 载荷构造（§3.4 错误码表 data 约定）。

// secFileIO SEC_006（data.reason，可附 detail）。
func secFileIO(reason, detail string) *errcode.Error {
	d := map[string]any{"reason": reason}
	if detail != "" {
		d["detail"] = detail
	}
	return errcode.ErrSecFileIOFailed.WithData(d)
}

// secBackupFailed SEC_005（data.target）。
func secBackupFailed(target string) *errcode.Error {
	return errcode.ErrSecBackupFailed.WithData(map[string]any{"target": target})
}

// secValidationRolledBack SEC_007（data.target / data.detail 校验器 stderr 首行脱敏摘要）。
func secValidationRolledBack(target, detail string) *errcode.Error {
	d := map[string]any{"target": target}
	if detail != "" {
		d["detail"] = detail
	}
	return errcode.ErrSecValidationFailedRolledBack.WithData(d)
}

// secReloadRolledBack SEC_008（data.target）。
func secReloadRolledBack(target string) *errcode.Error {
	return errcode.ErrSecReloadFailedRolledBack.WithData(map[string]any{"target": target})
}

// secNotEffectiveRolledBack SEC_009（data.target:"sshd_config"）。
func secNotEffectiveRolledBack(target string) *errcode.Error {
	return errcode.ErrSecNotEffectiveRolledBack.WithData(map[string]any{"target": target})
}

// secRollbackFailed SEC_010（data.target / data.reason）。
func secRollbackFailed(target, reason string) *errcode.Error {
	d := map[string]any{"target": target}
	if reason != "" {
		d["reason"] = reason
	}
	return errcode.ErrSecRollbackFailed.WithData(d)
}

// secCmdFailed SEC_020（data.reason）。
func secCmdFailed(reason string) *errcode.Error {
	d := map[string]any{}
	if reason != "" {
		d["reason"] = reason
	}
	return errcode.ErrSecFail2banCmdFailed.WithData(d)
}

// secServiceFailed SEC_022（data.action）。
func secServiceFailed(action string) *errcode.Error {
	return errcode.ErrSecFail2banServiceFailed.WithData(map[string]any{"action": action})
}

// secUserOpFailed SEC_031（data.command / data.reason 脱敏摘要）。
func secUserOpFailed(command, reason string) *errcode.Error {
	d := map[string]any{"command": command}
	if reason != "" {
		d["reason"] = reason
	}
	return errcode.ErrSecUserOpFailed.WithData(d)
}

// secPackageChannelUnavailable SEC_036（data.reason）。
func secPackageChannelUnavailable(reason string) *errcode.Error {
	d := map[string]any{}
	if reason != "" {
		d["reason"] = reason
	}
	return errcode.ErrSecPackageChannelUnavailable.WithData(d)
}

// secPackageQueryFailed SEC_037 / SEC_038 形状（data.reason）。
func secPackageQueryFailed(errSym string, reason string) *errcode.Error {
	d := map[string]any{}
	if reason != "" {
		d["reason"] = reason
	}
	if errSym == errcode.ErrSecIndexRefreshFailed.Symbol() {
		return errcode.ErrSecIndexRefreshFailed.WithData(d)
	}
	return errcode.ErrSecPackageQueryFailed.WithData(d)
}
