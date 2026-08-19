package service

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// ClaimService 负责认领申请业务。
type ClaimService struct {
	items         *repository.ItemRepository
	claims        *repository.ClaimRepository
	logs          *repository.StatusLogRepository
	notifications *repository.NotificationRepository
	db            *repository.DB
}

// NewClaimService 组装依赖。
func NewClaimService(db *repository.DB, items *repository.ItemRepository, claims *repository.ClaimRepository, logs *repository.StatusLogRepository, notifications *repository.NotificationRepository) *ClaimService {
	return &ClaimService{db: db, items: items, claims: claims, logs: logs, notifications: notifications}
}

// Submit 提交认领申请：物品 PENDING -> MATCHED 并写流水。
func (s *ClaimService) Submit(ctx context.Context, itemID, claimantID int64, description, proof string) (*model.Claim, *model.Item, error) {
	item, ok, err := s.items.GetByID(ctx, itemID)
	if err != nil {
		return nil, nil, model.Internal()
	}
	if !ok || item == nil {
		return nil, nil, model.NotFound("item")
	}
	if item.Status == model.StatusClosed || item.Status == model.StatusReturned {
		return nil, nil, model.Conflict("item is closed or returned", "status")
	}
	if !model.CanTransition(item.Status, model.StatusMatched) {
		return nil, nil, model.Conflict("cannot claim item in status "+string(item.Status), "status")
	}

	var claim *model.Claim
	var updated *model.Item
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		c := &model.Claim{
			ItemID:      itemID,
			ClaimantID:  claimantID,
			Description: description,
			Proof:       proof,
			Status:      model.ClaimPending,
		}
		claim, err = s.claims.CreateTx(ctx, tx, c)
		if err != nil {
			return err
		}
		updated, err = s.items.UpdateStatusTx(ctx, tx, itemID, model.StatusMatched)
		if err != nil {
			return err
		}
		if err := s.logs.AppendTx(ctx, tx, &model.StatusChangeLog{
			ItemID:     itemID,
			FromStatus: item.Status,
			ToStatus:   model.StatusMatched,
			OperatorID: claimantID,
			Reason:     "claim submitted",
		}); err != nil {
			return err
		}
		// 通知物品发布者：已有人提交认领。
		_, err = s.notifications.CreateTx(ctx, tx, &model.Notification{
			UserID:  item.PublisherID,
			ItemID:  itemID,
			Kind:    "claim_submitted",
			Message: "有人对你的物品提交了认领申请",
		})
		return err
	})
	if err != nil {
		return nil, nil, model.Internal()
	}
	return claim, updated, nil
}

// Verify 管理员核验认领申请，通过则 MATCHED -> VERIFIED。
func (s *ClaimService) Verify(ctx context.Context, claimID, reviewerID int64, approved bool, reason string) (*model.Claim, *model.Item, error) {
	claim, ok, err := s.claims.GetByID(ctx, claimID)
	if err != nil {
		return nil, nil, model.Internal()
	}
	if !ok {
		return nil, nil, model.NotFound("claim")
	}
	if claim.Status != model.ClaimPending {
		return nil, nil, model.Conflict("claim already processed", "status")
	}

	claimStatus := model.ClaimRejected
	if approved {
		claimStatus = model.ClaimApproved
	}

	// 非通过时仅更新认领状态，不改变物品状态。
	if !approved {
		var updatedClaim *model.Claim
		err := s.db.WithTx(ctx, func(tx pgx.Tx) error {
			updatedClaim, err = s.claims.UpdateStatusTx(ctx, tx, claimID, claimStatus, reviewerID)
			return err
		})
		if err != nil {
			return nil, nil, model.Internal()
		}
		return updatedClaim, nil, nil
	}

	item, ok, err := s.items.GetByID(ctx, claim.ItemID)
	if err != nil {
		return nil, nil, model.Internal()
	}
	if !ok || item == nil {
		return nil, nil, model.NotFound("item")
	}
	if !model.CanTransition(item.Status, model.StatusVerified) {
		return nil, nil, model.Conflict("cannot verify item in status "+string(item.Status), "status")
	}

	var out *model.Item
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		claim, err = s.claims.UpdateStatusTx(ctx, tx, claimID, claimStatus, reviewerID)
		if err != nil {
			return err
		}
		out, err = s.items.UpdateStatusTx(ctx, tx, item.ID, model.StatusVerified)
		if err != nil {
			return err
		}
		if err := s.logs.AppendTx(ctx, tx, &model.StatusChangeLog{
			ItemID:     item.ID,
			FromStatus: item.Status,
			ToStatus:   model.StatusVerified,
			OperatorID: reviewerID,
			Reason:     reason,
		}); err != nil {
			return err
		}
		// 通知认领人核验结果。
		_, err = s.notifications.CreateTx(ctx, tx, &model.Notification{
			UserID:  claim.ClaimantID,
			ItemID:  item.ID,
			Kind:    "claim_verified",
			Message: "你的认领申请已核验通过",
		})
		return err
	})
	if err != nil {
		return nil, nil, model.Internal()
	}
	return claim, out, nil
}

// Return 归还完成：VERIFIED -> RETURNED。
func (s *ClaimService) Return(ctx context.Context, itemID, operatorID int64, reason string) (*model.Item, error) {
	item, ok, err := s.items.GetByID(ctx, itemID)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok || item == nil {
		return nil, model.NotFound("item")
	}
	if !model.CanTransition(item.Status, model.StatusReturned) {
		return nil, model.Conflict("cannot return item in status "+string(item.Status), "status")
	}
	var updated *model.Item
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		updated, err = s.items.UpdateStatusTx(ctx, tx, itemID, model.StatusReturned)
		if err != nil {
			return err
		}
		if err := s.logs.AppendTx(ctx, tx, &model.StatusChangeLog{
			ItemID:     itemID,
			FromStatus: item.Status,
			ToStatus:   model.StatusReturned,
			OperatorID: operatorID,
			Reason:     reason,
		}); err != nil {
			return err
		}
		_, err = s.notifications.CreateTx(ctx, tx, &model.Notification{
			UserID:  item.PublisherID,
			ItemID:  itemID,
			Kind:    "item_returned",
			Message: "你的物品已完成归还",
		})
		return err
	})
	if err != nil {
		return nil, model.Internal()
	}
	return updated, nil
}

// StatusLogs 查询变更流水。
func (s *ClaimService) StatusLogs(ctx context.Context, itemID int64) ([]model.StatusChangeLog, error) {
	_, ok, err := s.items.GetByID(ctx, itemID)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok {
		return nil, model.NotFound("item")
	}
	logs, err := s.logs.ListByItem(ctx, itemID)
	if err != nil {
		return nil, model.Internal()
	}
	return logs, nil
}
