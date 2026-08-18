package service

import (
	"context"
	"testing"
	"time"

	"lostfound/internal/model"
)

func TestScoreMatch(t *testing.T) {
	base := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)
	target := &model.Item{
		Type:       model.ItemTypeLost,
		Category:   "书籍",
		Location:   "图书馆",
		OccurredAt: base,
	}
	window := 7 * 24 * time.Hour

	// 类别相同 +3，地点相同 +2，时间差 <= window/2 再 +1。
	exact := &model.Item{Category: "书籍", Location: "图书馆", OccurredAt: base.Add(time.Hour)}
	if got := scoreMatch(target, exact, window); got != 6 {
		t.Fatalf("expected score 6, got %d", got)
	}

	// 类别不同地点相同仅 +2。
	diffCat := &model.Item{Category: "箱子", Location: "图书馆", OccurredAt: base.Add(window)}
	if got := scoreMatch(target, diffCat, window); got != 2 {
		t.Fatalf("expected score 2, got %d", got)
	}
}

func TestStatsReportInvalidDimension(t *testing.T) {
	s := NewStatsService(nil) // Report 在维度非法时先返回 400，不会触达仓储。
	_, err := s.Report(context.Background(), StatsDimension("bogus"))
	if err == nil {
		t.Fatalf("expected error for invalid dimension")
	}
	if ae, ok := err.(*model.AppError); !ok || ae.Kind != 400 {
		t.Fatalf("expected 400, got %v", err)
	}
}
