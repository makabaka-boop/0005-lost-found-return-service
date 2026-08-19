package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// SchedulerService 负责后台定时自动关闭超期未处理记录。
type SchedulerService struct {
	db      *repository.DB
	history *repository.ItemHistoryRepository
	items   *repository.ItemRepository
	logs    *repository.StatusLogRepository
}

func NewSchedulerService(db *repository.DB, history *repository.ItemHistoryRepository, items *repository.ItemRepository, logs *repository.StatusLogRepository) *SchedulerService {
	return &SchedulerService{db: db, history: history, items: items, logs: logs}
}

// CloseOverdue 关闭所有 occurred_at 早于阈值（当前时间减去 overdue）仍未处理的物品，
// operator 记为 system 并写流水。返回关闭数量。
func (s *SchedulerService) CloseOverdue(ctx context.Context, overdue time.Duration, limit int) (int, error) {
	threshold := time.Now().Add(-overdue)
	items, err := s.history.ListOverdue(ctx, threshold, limit)
	if err != nil {
		return 0, model.Internal()
	}

	closed := 0
	for _, it := range items {
		if it.Status == model.StatusMatched || it.Status == model.StatusVerified {
			// 仅关闭仍可流转到 CLOSED 的状态；MATCHED/VERIFIED 合法流转到 CLOSED。
		} else if it.Status != model.StatusPending {
			continue
		}
		if !model.CanTransition(it.Status, model.StatusClosed) {
			continue
		}

		// 在事务内更新状态并写流水，避免并发下产生脏流水。
		err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
			_, err := s.items.UpdateStatusTx(ctx, tx, it.ID, model.StatusClosed)
			if err != nil {
				return err
			}
			return s.logs.AppendTx(ctx, tx, &model.StatusChangeLog{
				ItemID:     it.ID,
				FromStatus: it.Status,
				ToStatus:   model.StatusClosed,
				OperatorID: model.SystemOperatorID,
				Reason:     model.SystemReason,
			})
		})
		if err != nil {
			// 单条失败不中断整批处理。
			continue
		}
		closed++
	}
	return closed, nil
}
