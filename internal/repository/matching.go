package repository

import (
	"context"
	"time"

	"lostfound/internal/model"
)

// MatchCandidate 匹配建议候选：物品及其与目标物品的相似度得分。
type MatchCandidate struct {
	Item model.Item `json:"item"`
	// Score 越高越接近，基于类别相同 + 地点相同 + 时间窗口得分。
	Score int `json:"score"`
}

// MatchingRepository 提供失物—招领匹配所需的查询能力。
type MatchingRepository struct {
	q Q
}

func NewMatchingRepository(q Q) *MatchingRepository {
	return &MatchingRepository{q: q}
}

// FindCandidates 返回与 target 类型相反、类别相同且在时间窗口内的候选物品列表。
func (r *MatchingRepository) FindCandidates(ctx context.Context, target *model.Item, window time.Duration, limit int) ([]model.Item, error) {
	opposite := model.ItemTypeFound
	if target.Type == model.ItemTypeFound {
		opposite = model.ItemTypeLost
	}
	if limit <= 0 {
		limit = 20
	}
	lower := target.OccurredAt.Add(-window)
	upper := target.OccurredAt.Add(window)

	rows, err := r.q.Query(ctx,
		itemSelect+` WHERE i.type = $1 AND i.category = $2 AND i.occurred_at >= $3 AND i.occurred_at <= $4
		 ORDER BY i.created_at DESC LIMIT $5`,
		string(opposite), target.Category, lower, upper, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Item, 0)
	for rows.Next() {
		var it model.Item
		if err := rows.Scan(&it.ID, &it.Type, &it.Title, &it.Category, &it.Location, &it.OccurredAt,
			&it.Contact, &it.ContactType, &it.Description, &it.Status, &it.PublisherID,
			&it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
