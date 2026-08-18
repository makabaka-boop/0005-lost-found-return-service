package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
)

// FlagFilter 举报列表检索过滤条件。
type FlagFilter struct {
	Status *model.FlagStatus
	Limit  int
}

// FlagRepository 管理举报持久化。
type FlagRepository struct {
	q Q
}

func NewFlagRepository(q Q) *FlagRepository {
	return &FlagRepository{q: q}
}

// Create 新建举报记录。
func (r *FlagRepository) Create(ctx context.Context, f *model.Flag) (*model.Flag, error) {
	out := &model.Flag{}
	err := r.q.QueryRow(ctx,
		`INSERT INTO item_flags (item_id, reporter_id, reason, status)
		 VALUES ($1,$2,$3,$4)
		 RETURNING id, item_id, reporter_id, reason, status, reviewed_by, reviewed_at, disposition, created_at`,
		f.ItemID, f.ReporterID, f.Reason, f.Status).
		Scan(&out.ID, &out.ItemID, &out.ReporterID, &out.Reason, &out.Status,
			&out.ReviewedBy, &out.ReviewedAt, &out.Disposition, &out.CreatedAt)
	return out, err
}

// ListPending 返回待处理的举报，按创建时间升序。
func (r *FlagRepository) ListPending(ctx context.Context, limit int) ([]model.Flag, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.q.Query(ctx,
		`SELECT id, item_id, reporter_id, reason, status, reviewed_by, reviewed_at, disposition, created_at
		 FROM item_flags WHERE status = 'PENDING' ORDER BY created_at, id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flags := make([]model.Flag, 0)
	for rows.Next() {
		var f model.Flag
		if err := rows.Scan(&f.ID, &f.ItemID, &f.ReporterID, &f.Reason, &f.Status,
			&f.ReviewedBy, &f.ReviewedAt, &f.Disposition, &f.CreatedAt); err != nil {
			return nil, err
		}
		flags = append(flags, f)
	}
	return flags, rows.Err()
}

// GetByID 按 ID 查询举报。
func (r *FlagRepository) GetByID(ctx context.Context, id int64) (*model.Flag, bool, error) {
	f := &model.Flag{}
	err := r.q.QueryRow(ctx,
		`SELECT id, item_id, reporter_id, reason, status, reviewed_by, reviewed_at, disposition, created_at
		 FROM item_flags WHERE id = $1`, id).
		Scan(&f.ID, &f.ItemID, &f.ReporterID, &f.Reason, &f.Status,
			&f.ReviewedBy, &f.ReviewedAt, &f.Disposition, &f.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return f, true, nil
}

// UpdateStatusTx 在事务内更新举报处理结果。
func (r *FlagRepository) UpdateStatusTx(ctx context.Context, tx pgx.Tx, id int64, status model.FlagStatus, reviewer int64, disposition string) (*model.Flag, error) {
	now := time.Now()
	f := &model.Flag{}
	err := tx.QueryRow(ctx,
		`UPDATE item_flags SET status = $2, reviewed_by = $3, reviewed_at = $4, disposition = $5 WHERE id = $1
		 RETURNING id, item_id, reporter_id, reason, status, reviewed_by, reviewed_at, disposition, created_at`,
		id, status, reviewer, now, disposition).
		Scan(&f.ID, &f.ItemID, &f.ReporterID, &f.Reason, &f.Status,
			&f.ReviewedBy, &f.ReviewedAt, &f.Disposition, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}
