package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
)

// StatusLogRepository 管理变更流水（只追加）。
type StatusLogRepository struct {
	q Q
}

func NewStatusLogRepository(q Q) *StatusLogRepository {
	return &StatusLogRepository{q: q}
}

// AppendTx 在事务内追加一条流水。
func (r *StatusLogRepository) AppendTx(ctx context.Context, tx pgx.Tx, log *model.StatusChangeLog) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO status_change_logs (item_id, from_status, to_status, operator_id, reason)
		 VALUES ($1,$2,$3,$4,$5)`,
		log.ItemID, log.FromStatus, log.ToStatus, log.OperatorID, log.Reason)
	return err
}

// ListByItem 按物品 ID 查询全部流水，按 ID 递增。
func (r *StatusLogRepository) ListByItem(ctx context.Context, itemID int64) ([]model.StatusChangeLog, error) {
	rows, err := r.q.Query(ctx,
		`SELECT id, item_id, from_status, to_status, operator_id, reason, created_at
		 FROM status_change_logs WHERE item_id = $1 ORDER BY id`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]model.StatusChangeLog, 0)
	for rows.Next() {
		var l model.StatusChangeLog
		if err := rows.Scan(&l.ID, &l.ItemID, &l.FromStatus, &l.ToStatus, &l.OperatorID, &l.Reason, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
