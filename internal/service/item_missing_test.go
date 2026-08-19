package service

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// fakeRow 永远返回 pgx.ErrNoRows，模拟“数据库中不存在该行”。
type fakeRow struct{}

func (fakeRow) Scan(_ ...any) error { return pgx.ErrNoRows }

// fakeQ 最小 Q 实现，所有行查询都返回“无该行”。
type fakeQ struct{}

func (fakeQ) Exec(_ context.Context, _ string, _ ...interface{}) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (fakeQ) Query(_ context.Context, _ string, _ ...interface{}) (pgx.Rows, error) {
	return nil, nil
}

func (fakeQ) QueryRow(_ context.Context, _ string, _ ...interface{}) pgx.Row {
	return fakeRow{}
}

// TestGetMissingItemReturnsNotFound 覆盖 GET /api/v1/items/{id}：
// 当 item ID 不存在时，应返回 404，而非 200 + null 响应体。
func TestGetMissingItemReturnsNotFound(t *testing.T) {
	repo := repository.NewItemRepository(fakeQ{})
	svc := NewItemService(nil, repo, nil, nil)

	_, err := svc.Get(context.Background(), 999)
	if err == nil {
		t.Fatalf("查询不存在的物品应返回 404，实际返回 nil error（缺陷：响应 200 且 body 为 null）")
	}
	ae, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("期望 *model.AppError，得到 %T: %v", err, err)
	}
	if ae.Kind != 404 {
		t.Fatalf("期望 404 NotFound，实际 Kind=%d (%v)", ae.Kind, err)
	}
}

// TestSubmitMissingItemReturnsNotFound 覆盖 POST /api/v1/items/{id}/claims：
// 当 item ID 不存在时，应返回 404，而非对 nil item 解引用导致 panic/500。
func TestSubmitMissingItemReturnsNotFound(t *testing.T) {
	repo := repository.NewItemRepository(fakeQ{})
	svc := NewClaimService(nil, repo, nil, nil, nil)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("认领不存在的物品触发了 panic（缺陷：nil 指针解引用）：%v", r)
		}
	}()

	_, _, err := svc.Submit(context.Background(), 999, 1, "描述", "凭证")
	if err == nil {
		t.Fatalf("认领不存在的物品应返回 404，实际返回 nil error")
	}
	ae, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("期望 *model.AppError，得到 %T: %v", err, err)
	}
	if ae.Kind != 404 {
		t.Fatalf("期望 404 NotFound，实际 Kind=%d (%v)", ae.Kind, err)
	}
}

// TestReturnMissingItemReturnsNotFound 覆盖 POST /api/v1/items/{id}/return：
// 当 item ID 不存在时，应返回 404，而非对 nil item 解引用。
func TestReturnMissingItemReturnsNotFound(t *testing.T) {
	repo := repository.NewItemRepository(fakeQ{})
	svc := NewClaimService(nil, repo, nil, nil, nil)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("归还不存在的物品触发了 panic（缺陷：nil 指针解引用）：%v", r)
		}
	}()

	_, err := svc.Return(context.Background(), 999, 1, "原因")
	if err == nil {
		t.Fatalf("归还不存在的物品应返回 404，实际返回 nil error")
	}
	ae, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("期望 *model.AppError，得到 %T: %v", err, err)
	}
	if ae.Kind != 404 {
		t.Fatalf("期望 404 NotFound，实际 Kind=%d (%v)", ae.Kind, err)
	}
}
