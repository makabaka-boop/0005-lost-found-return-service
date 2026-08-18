package repository

import (
	"context"
	"time"

	"lostfound/internal/model"
)

// StatsRepository 提供统计报表查询能力。
type StatsRepository struct {
	q Q
}

func NewStatsRepository(q Q) *StatsRepository {
	return &StatsRepository{q: q}
}

// CountByCategory 按类别统计物品数量。
func (r *StatsRepository) CountByCategory(ctx context.Context) ([]model.StatsRow, error) {
	return r.groupBy(ctx, "category")
}

// CountByStatus 按状态统计物品数量。
func (r *StatsRepository) CountByStatus(ctx context.Context) ([]model.StatsRow, error) {
	return r.groupBy(ctx, "status")
}

// CountByDate 按发生日期统计物品数量。
func (r *StatsRepository) CountByDate(ctx context.Context) ([]model.StatsRow, error) {
	rows, err := r.q.Query(ctx,
		`SELECT to_char(occurred_at, 'YYYY-MM-DD') AS day, count(*)
		 FROM items GROUP BY day ORDER BY day`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.StatsRow, 0)
	for rows.Next() {
		var sr model.StatsRow
		if err := rows.Scan(&sr.Key, &sr.Count); err != nil {
			return nil, err
		}
		out = append(out, sr)
	}
	return out, rows.Err()
}

func (r *StatsRepository) groupBy(ctx context.Context, column string) ([]model.StatsRow, error) {
	rows, err := r.q.Query(ctx, `SELECT `+column+` AS key, count(*) FROM items GROUP BY `+column+` ORDER BY count(*) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.StatsRow, 0)
	for rows.Next() {
		var sr model.StatsRow
		if err := rows.Scan(&sr.Key, &sr.Count); err != nil {
			return nil, err
		}
		out = append(out, sr)
	}
	return out, rows.Err()
}

// CountByCategoryInWindow 统计指定时间窗口内各物品数量（调度器自动关闭场景所需）。
func (r *StatsRepository) OccurredBefore(ctx context.Context, threshold time.Time) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT count(*) FROM items WHERE occurred_at < $1 AND status NOT IN ('RETURNED','CLOSED')`, threshold).
		Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}
