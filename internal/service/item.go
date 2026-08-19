package service

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// ItemService 负责物品业务规则与状态机。
type ItemService struct {
	items         *repository.ItemRepository
	logs          *repository.StatusLogRepository
	notifications *repository.NotificationRepository
	db            *repository.DB
}

// NewItemService 组装依赖。
func NewItemService(db *repository.DB, items *repository.ItemRepository, logs *repository.StatusLogRepository, notifications *repository.NotificationRepository) *ItemService {
	return &ItemService{db: db, items: items, logs: logs, notifications: notifications}
}

// Create 发布物品。
func (s *ItemService) Create(ctx context.Context, publisherID int64, item *model.Item) (*model.Item, error) {
	item.Status = model.StatusPending
	return s.items.Create(ctx, item)
}

// Get 查询物品详情。
func (s *ItemService) Get(ctx context.Context, id int64) (*model.Item, error) {
	item, ok, err := s.items.GetByID(ctx, id)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok {
		return nil, model.NotFound("item")
	}
	return item, nil
}

// List 检索物品列表。
func (s *ItemService) List(ctx context.Context, f repository.ItemFilter) ([]model.Item, int64, error) {
	if err := validateItemListFilter(f); err != nil {
		return nil, 0, err
	}
	items, total, err := s.items.List(ctx, f)
	if err != nil {
		return nil, 0, model.Internal()
	}
	return items, total, nil
}

func validateItemListFilter(f repository.ItemFilter) *model.AppError {
	var from, to time.Time
	if f.From != nil && strings.TrimSpace(*f.From) != "" {
		parsed, err := time.Parse(time.RFC3339, *f.From)
		if err != nil {
			return model.BadRequest("invalid_from", "from must be RFC3339", "from", nil)
		}
		from = parsed
	}
	if f.To != nil && strings.TrimSpace(*f.To) != "" {
		parsed, err := time.Parse(time.RFC3339, *f.To)
		if err != nil {
			return model.BadRequest("invalid_to", "to must be RFC3339", "to", nil)
		}
		to = parsed
	}
	if !from.IsZero() && !to.IsZero() && from.After(to) {
		return model.BadRequest("invalid_time_range", "from must not be after to", "to", nil)
	}
	return nil
}

// Close 关闭物品记录，写流水。
func (s *ItemService) Close(ctx context.Context, id, operatorID int64, reason string) (*model.Item, error) {
	item, ok, err := s.items.GetByID(ctx, id)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok {
		return nil, model.NotFound("item")
	}
	if item.Status == model.StatusClosed {
		return nil, model.Conflict("item already closed", "status")
	}
	if !model.CanTransition(item.Status, model.StatusClosed) {
		return nil, model.Conflict("cannot close item in status "+string(item.Status), "status")
	}

	var updated *model.Item
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		updated, err = s.items.UpdateStatusTx(ctx, tx, id, model.StatusClosed)
		if err != nil {
			return err
		}
		if err := s.logs.AppendTx(ctx, tx, &model.StatusChangeLog{
			ItemID:     id,
			FromStatus: item.Status,
			ToStatus:   model.StatusClosed,
			OperatorID: operatorID,
			Reason:     reason,
		}); err != nil {
			return err
		}
		_, err = s.notifications.CreateTx(ctx, tx, &model.Notification{
			UserID:  item.PublisherID,
			ItemID:  id,
			Kind:    "item_closed",
			Message: "你的物品记录已被关闭",
		})
		return err
	})
	if err != nil {
		return nil, model.Internal()
	}
	return updated, nil
}
