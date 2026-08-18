package model

import "time"

// FlagStatus 举报处理状态。
type FlagStatus string

const (
	FlagPending   FlagStatus = "PENDING"
	FlagReviewed  FlagStatus = "REVIEWED"
	FlagDismissed FlagStatus = "DISMISSED"
)

// Flag 对应 item_flags 表，记录用户对可疑物品的举报。
type Flag struct {
	ID          int64      `json:"id"`
	ItemID      int64      `json:"item_id"`
	ReporterID  int64      `json:"reporter_id"`
	Reason      string     `json:"reason"`
	Status      FlagStatus `json:"status"`
	ReviewedBy  *int64     `json:"reviewed_by"`
	ReviewedAt  *time.Time `json:"reviewed_at"`
	Disposition string     `json:"disposition"`
	CreatedAt   time.Time  `json:"created_at"`
}
