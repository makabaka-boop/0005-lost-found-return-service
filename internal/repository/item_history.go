package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
)

// ItemHistoryRepository 提供后台任务所需的批量查询与超期物品定位能力。
type ItemHistoryRepository struct {
	q Q
}

func NewItemHistoryRepository(q Q) *ItemHistoryRepository {
	return &ItemHistoryRepository{q: q}
}

// OverdueItem 表示一条超期未处理的物品记录。
type OverdueItem struct {
	ID        int64            `json:"id"`
	Status    model.ItemStatus `json:"status"`
	CreatedAt time.Time        `json:"created_at"`
}

// ListOverdue 返回 occurred_at 早于 threshold 且仍未关闭/归还的未处理物品。
func (r *ItemHistoryRepository) ListOverdue(ctx context.Context, threshold time.Time, limit int) ([]OverdueItem, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.q.Query(ctx,
		`SELECT id, status, created_at FROM items
		 WHERE occurred_at < $1 AND status NOT IN ('RETURNED','CLOSED')
		 ORDER BY created_at, id LIMIT $2`, threshold, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]OverdueItem, 0)
	for rows.Next() {
		var o OverdueItem
		if err := rows.Scan(&o.ID, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// UpdateStatusTx 在事务内更新物品状态，供调度器关闭超期记录。
func (r *ItemHistoryRepository) UpdateStatusTx(ctx context.Context, tx pgx.Tx, id int64, to model.ItemStatus) (*model.Item, error) {
	return (&ItemRepository{q: tx}).UpdateStatusTx(ctx, tx, id, to)
}
