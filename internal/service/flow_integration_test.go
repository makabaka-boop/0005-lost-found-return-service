package service_test

import (
	"context"
	"os"
	"testing"
	"time"

	"lostfound/internal/model"
	"lostfound/internal/repository"
	"lostfound/internal/service"
)

func setup(t *testing.T) *repository.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	db, err := repository.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)
	return db
}

func TestFullStateFlowAndLogs(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	pool := db.Pool()
	userRepo := repository.NewUserRepository(pool)
	admin, err := userRepo.GetOrCreate(ctx, 11, model.RoleAdmin)
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	user, err := userRepo.GetOrCreate(ctx, 22, model.RoleUser)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	itemRepo := repository.NewItemRepository(pool)
	claimRepo := repository.NewClaimRepository(pool)
	logRepo := repository.NewStatusLogRepository(pool)
	notifRepo := repository.NewNotificationRepository(pool)

	itemSvc := service.NewItemService(db, itemRepo, logRepo, notifRepo)
	claimSvc := service.NewClaimService(db, itemRepo, claimRepo, logRepo, notifRepo)

	item := &model.Item{
		Type:        model.ItemTypeLost,
		Title:       "测试物品",
		Category:    "书籍",
		Location:    "教学楼",
		OccurredAt:  time.Now().Add(-time.Hour),
		Contact:     "13800138000",
		ContactType: model.ContactPhone,
		PublisherID: user.ID,
	}
	created, err := itemSvc.Create(ctx, user.ID, item)
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	if created.Status != model.StatusPending {
		t.Fatalf("expected PENDING, got %s", created.Status)
	}

	// 提交认领 -> MATCHED
	claim, _, err := claimSvc.Submit(ctx, created.ID, admin.ID, "这是我的", "学生证照片")
	if err != nil {
		t.Fatalf("submit claim: %v", err)
	}
	if claim.Status != model.ClaimPending {
		t.Fatalf("expected claim PENDING")
	}

	// 核验通过 -> VERIFIED
	_, itemAfterVerify, err := claimSvc.Verify(ctx, claim.ID, admin.ID, true, "核验通过")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if itemAfterVerify.Status != model.StatusVerified {
		t.Fatalf("expected VERIFIED, got %s", itemAfterVerify.Status)
	}

	// 归还 -> RETURNED
	_, err = claimSvc.Return(ctx, created.ID, admin.ID, "已归还")
	if err != nil {
		t.Fatalf("return: %v", err)
	}

	// 已归还再关闭 -> 409
	_, err = itemSvc.Close(ctx, created.ID, admin.ID, "重复关闭")
	if err == nil {
		t.Fatalf("expected close to fail on RETURNED")
	}
	if ae, ok := err.(*model.AppError); !ok || ae.Kind != 409 {
		t.Fatalf("expected 409 conflict, got %v", err)
	}

	// 流水应 >= 3
	logs, err := claimSvc.StatusLogs(ctx, created.ID)
	if err != nil {
		t.Fatalf("list logs: %v", err)
	}
	if len(logs) < 3 {
		t.Fatalf("expected >=3 logs, got %d", len(logs))
	}

	// 流水唯一递增
	seen := map[int64]bool{}
	var prev int64
	for i, l := range logs {
		if seen[l.ID] {
			t.Fatalf("duplicate log id %d", l.ID)
		}
		seen[l.ID] = true
		if i > 0 && l.ID <= prev {
			t.Fatalf("log ids not strictly increasing")
		}
		prev = l.ID
	}

	// 非法流转验证：PENDING 物品不能直接 RETURNED
	item2 := &model.Item{
		Type: model.ItemTypeFound, Title: "t", Category: "书籍", Location: "L",
		OccurredAt: time.Now().Add(-time.Hour), Contact: "13800138001",
		ContactType: model.ContactPhone, PublisherID: user.ID,
	}
	created2, _ := itemSvc.Create(ctx, user.ID, item2)
	if _, err := claimSvc.Return(ctx, created2.ID, admin.ID, "x"); err == nil {
		t.Fatalf("expected invalid transition PENDING->RETURNED to fail")
	}
}
