package model

// StatsRow 统计报表单行结果。
type StatsRow struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

// StatsResult 统计报表整体结果。
type StatsResult struct {
	Dimension string     `json:"dimension"`
	Rows      []StatsRow `json:"rows"`
}
