package fileman

import (
	"context"
	"time"
)

// TrashCleanupRepo 读写 trash_cleanup 单行（id=1，迁移 031）。
type TrashCleanupRepo struct{ x Executor }

// NewTrashCleanupRepo 构造绑定给定执行器的仓储。
func NewTrashCleanupRepo(x Executor) *TrashCleanupRepo { return &TrashCleanupRepo{x: x} }

// Get 读取单行。行不存在返回包装后的错误（迁移会插入这一行）。
func (r *TrashCleanupRepo) Get(ctx context.Context) (TrashCleanup, error) {
	var enabled, days any
	var updatedAt any
	err := r.x.QueryRowContext(ctx,
		`SELECT enabled, retain_days, updated_at FROM trash_cleanup WHERE id = 1`).
		Scan(&enabled, &days, &updatedAt)
	if err != nil {
		return TrashCleanup{}, wrapErr("trash cleanup get", err)
	}
	on, err := scanBool(enabled)
	if err != nil {
		return TrashCleanup{}, wrapErr("trash cleanup enabled", err)
	}
	n, err := scanInt(days)
	if err != nil {
		return TrashCleanup{}, wrapErr("trash cleanup retain_days", err)
	}
	t, err := scanTime(updatedAt)
	if err != nil {
		return TrashCleanup{}, wrapErr("trash cleanup updated_at", err)
	}
	return TrashCleanup{Enabled: on, RetainDays: n, UpdatedAt: t}, nil
}

// Update 改写单行。retainDays 的 1–90 由服务层先校验，表上的 CHECK 再兜一层。
func (r *TrashCleanupRepo) Update(ctx context.Context, enabled bool, retainDays int, at time.Time) error {
	flag := 0
	if enabled {
		flag = 1
	}
	_, err := r.x.ExecContext(ctx,
		`UPDATE trash_cleanup SET enabled = ?, retain_days = ?, updated_at = ? WHERE id = 1`,
		flag, retainDays, formatTime(at))
	return wrapErr("trash cleanup update", err)
}

func scanInt(src any) (int, error) {
	switch v := src.(type) {
	case int64:
		return int(v), nil
	case int:
		return v, nil
	default:
		return 0, wrapErr("scan int", errUnexpected(src))
	}
}

func scanBool(src any) (bool, error) {
	n, err := scanInt(src)
	if err != nil {
		return false, err
	}
	return n != 0, nil
}

type unexpectedType struct{ v any }

func (e unexpectedType) Error() string { return "unexpected type" }

func errUnexpected(v any) error { return unexpectedType{v: v} }
