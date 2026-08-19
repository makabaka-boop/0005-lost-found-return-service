package service

import (
	"context"
	"time"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// defaultMatchWindow 匹配建议默认时间窗口。
const defaultMatchWindow = 7 * 24 * time.Hour

// MatchingService 提供失物—招领匹配建议。
type MatchingService struct {
	matching *repository.MatchingRepository
	items    *repository.ItemRepository
}

func NewMatchingService(matching *repository.MatchingRepository, items *repository.ItemRepository) *MatchingService {
	return &MatchingService{matching: matching, items: items}
}

// Suggest 基于目标物品返回候选匹配列表，按相似度降序。
func (s *MatchingService) Suggest(ctx context.Context, itemID int64, window time.Duration) ([]repository.MatchCandidate, error) {
	if window <= 0 {
		window = defaultMatchWindow
	}
	target, ok, err := s.items.GetByID(ctx, itemID)
	if err != nil {
		return nil, model.Internal()
	}
	if !ok || target == nil {
		return nil, model.NotFound("item")
	}
	candidates, err := s.matching.FindCandidates(ctx, target, window, 20)
	if err != nil {
		return nil, model.Internal()
	}

	out := make([]repository.MatchCandidate, 0, len(candidates))
	for _, c := range candidates {
		out = append(out, repository.MatchCandidate{
			Item:  c,
			Score: scoreMatch(target, &c, window),
		})
	}
	// 按得分降序稳定排序（插入排序）。
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1].Score < out[j].Score; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out, nil
}

// scoreMatch 计算候选与目标的相似度：类别相同 +3，地点相同 +2，时间越近 +1。
func scoreMatch(target, candidate *model.Item, window time.Duration) int {
	score := 0
	if target.Category == candidate.Category {
		score += 3
	}
	if target.Location == candidate.Location {
		score += 2
	}
	delta := target.OccurredAt.Sub(candidate.OccurredAt)
	if delta < 0 {
		delta = -delta
	}
	if delta <= window/2 {
		score++
	}
	return score
}
