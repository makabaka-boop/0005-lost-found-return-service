package service

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// FlagService 负责举报与审核队列业务。
type FlagService struct {
	flags         *repository.FlagRepository
	items         *repository.ItemRepository
	notifications *repository.NotificationRepository
	db            *repository.DB
}

func NewFlagService(db *repository.DB, flags *repository.FlagRepository, items *repository.ItemRepository, notifications *repository.NotificationRepository) *FlagService {
	return &FlagService{db: db, flags: flags, items: items, notifications: notifications}
}

// Submit 用户举报可疑物品。
func (s *FlagService) Submit(ctx context.Context, itemID, reporterID int64, reason string) (*model.Flag, error) {
	item, ok, err := s.items.GetByID(ctx, itemID)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok || item == nil {
		return nil, model.NotFound("item")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, model.BadRequest("invalid_reason", "reason must not be empty", "reason", nil)
	}
	f := &model.Flag{
		ItemID:     itemID,
		ReporterID: reporterID,
		Reason:     reason,
		Status:     model.FlagPending,
	}
	created, err := s.flags.Create(ctx, f)
	if err != nil {
		return nil, model.Internal()
	}
	return created, nil
}

// ListPending 返回待审核举报队列。
func (s *FlagService) ListPending(ctx context.Context, limit int) ([]model.Flag, error) {
	flags, err := s.flags.ListPending(ctx, limit)
	if err != nil {
		return nil, model.Internal()
	}
	return flags, nil
}

// Review 管理员标注举报处理结果。
func (s *FlagService) Review(ctx context.Context, flagID, reviewerID int64, approved bool, disposition string) (*model.Flag, error) {
	flag, ok, err := s.flags.GetByID(ctx, flagID)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok {
		return nil, model.NotFound("flag")
	}
	if flag.Status != model.FlagPending {
		return nil, model.Conflict("flag already reviewed", "status")
	}

	status := model.FlagDismissed
	if approved {
		status = model.FlagReviewed
	}

	var updated *model.Flag
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		updated, err = s.flags.UpdateStatusTx(ctx, tx, flagID, status, reviewerID, disposition)
		if err != nil {
			return err
		}
		// 举报确认后向举报人发送通知。
		_, err = s.notifications.CreateTx(ctx, tx, &model.Notification{
			UserID:  flag.ReporterID,
			ItemID:  flag.ItemID,
			Kind:    "flag_reviewed",
			Message: "你的举报已被处理：" + disposition,
		})
		return err
	})
	if err != nil {
		return nil, model.Internal()
	}
	return updated, nil
}

// ReviewBatch 管理员批量审核举报，返回成功处理的条数。
func (s *FlagService) ReviewBatch(ctx context.Context, reviewerID int64, ids []int64, approved bool, disposition string) (int, error) {
	if len(ids) == 0 {
		return 0, model.BadRequest("empty_ids", "ids must not be empty", "ids", nil)
	}
	processed := 0
	for _, id := range ids {
		if _, err := s.Review(ctx, id, reviewerID, approved, disposition); err == nil {
			processed++
		}
		// 单条冲突（如已处理）不中断整批，仅跳过。
	}
	return processed, nil
}
