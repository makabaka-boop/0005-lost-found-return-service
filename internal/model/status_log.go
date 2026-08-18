package model

import "time"

// StatusChangeLog 对应 status_change_logs 表，只追加。
type StatusChangeLog struct {
	ID         int64      `json:"id"`
	ItemID     int64      `json:"item_id"`
	FromStatus ItemStatus `json:"from_status"`
	ToStatus   ItemStatus `json:"to_status"`
	OperatorID int64      `json:"operator_id"`
	Reason     string     `json:"reason"`
	CreatedAt  time.Time  `json:"created_at"`
}
