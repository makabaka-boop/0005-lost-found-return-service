package service

import (
	"context"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// StatsDimension 统计维度枚举。
type StatsDimension string

const (
	StatsByCategory StatsDimension = "category"
	StatsByStatus   StatsDimension = "status"
	StatsByDate     StatsDimension = "date"
)

// StatsService 提供按类别/状态/日期汇总的统计报表。
type StatsService struct {
	stats *repository.StatsRepository
}

func NewStatsService(stats *repository.StatsRepository) *StatsService {
	return &StatsService{stats: stats}
}

// Report 依据维度返回统计汇总。
func (s *StatsService) Report(ctx context.Context, dimension StatsDimension) (*model.StatsResult, error) {
	var rows []model.StatsRow
	var err error
	switch dimension {
	case StatsByCategory:
		rows, err = s.stats.CountByCategory(ctx)
	case StatsByStatus:
		rows, err = s.stats.CountByStatus(ctx)
	case StatsByDate:
		rows, err = s.stats.CountByDate(ctx)
	default:
		return nil, model.BadRequest("invalid_dimension", "dimension must be category|status|date", "dimension", nil)
	}
	if err != nil {
		return nil, model.Internal()
	}
	return &model.StatsResult{Dimension: string(dimension), Rows: rows}, nil
}
