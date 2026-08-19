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

// TestItemListWithoutTo 复现：GET /api/v1/items 不带 to 参数时稳定返回 500。
// 发布一笔物品后，用不带时间上界的常规过滤条件检索列表，应该能正常返回，
// 但当前实现会在构造 SQL 时塞入多余的 nil 参数，导致查询报错并转化为 500。
func TestItemListWithoutTo(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	db, err := repository.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)

	ctx := context.Background()
	pool := db.Pool()

	userRepo := repository.NewUserRepository(pool)
	user, err := userRepo.GetOrCreate(ctx, 33, model.RoleUser)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	itemRepo := repository.NewItemRepository(pool)
	logRepo := repository.NewStatusLogRepository(pool)
	notifRepo := repository.NewNotificationRepository(pool)
	itemSvc := service.NewItemService(db, itemRepo, logRepo, notifRepo)

	// 发布一笔物品。
	item := &model.Item{
		Type:        model.ItemTypeLost,
		Title:       "校园卡",
		Category:    "证件",
		Location:    "图书馆",
		OccurredAt:  time.Now().Add(-time.Hour),
		Contact:     "13800138000",
		ContactType: model.ContactPhone,
		PublisherID: user.ID,
	}
	if _, err := itemSvc.Create(ctx, user.ID, item); err != nil {
		t.Fatalf("create item: %v", err)
	}

	// 不带 to 的常规检索（等价于 GET /api/v1/items 无 to 参数）。
	items, total, err := itemSvc.List(ctx, repository.ItemFilter{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list without to failed (expected success), got: %v", err)
	}
	if total < 1 || len(items) < 1 {
		t.Fatalf("expected at least 1 item, got total=%d len=%d", total, len(items))
	}
}

// TestItemListWithTo 对照：显式传 to 时列表能正常返回。
func TestItemListWithTo(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	db, err := repository.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)

	ctx := context.Background()
	pool := db.Pool()

	userRepo := repository.NewUserRepository(pool)
	user, err := userRepo.GetOrCreate(ctx, 34, model.RoleUser)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	itemRepo := repository.NewItemRepository(pool)
	logRepo := repository.NewStatusLogRepository(pool)
	notifRepo := repository.NewNotificationRepository(pool)
	itemSvc := service.NewItemService(db, itemRepo, logRepo, notifRepo)

	item := &model.Item{
		Type:        model.ItemTypeLost,
		Title:       "校园卡",
		Category:    "证件",
		Location:    "图书馆",
		OccurredAt:  time.Now().Add(-time.Hour),
		Contact:     "13800138000",
		ContactType: model.ContactPhone,
		PublisherID: user.ID,
	}
	if _, err := itemSvc.Create(ctx, user.ID, item); err != nil {
		t.Fatalf("create item: %v", err)
	}

	to := time.Now().Add(time.Hour).Format(time.RFC3339)
	items, total, err := itemSvc.List(ctx, repository.ItemFilter{To: &to, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list with to failed, got: %v", err)
	}
	if total < 1 || len(items) < 1 {
		t.Fatalf("expected at least 1 item, got total=%d len=%d", total, len(items))
	}
}
