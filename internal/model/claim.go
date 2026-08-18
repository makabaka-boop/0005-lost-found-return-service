package model

import "time"

// ClaimStatus 认领状态。
type ClaimStatus string

const (
	ClaimPending  ClaimStatus = "PENDING"
	ClaimApproved ClaimStatus = "APPROVED"
	ClaimRejected ClaimStatus = "REJECTED"
)

// Claim 对应 claims 表。
type Claim struct {
	ID          int64       `json:"id"`
	ItemID      int64       `json:"item_id"`
	ClaimantID  int64       `json:"claimant_id"`
	Description string      `json:"description"`
	Proof       string      `json:"proof"`
	Status      ClaimStatus `json:"status"`
	ReviewedBy  *int64      `json:"reviewed_by"`
	ReviewedAt  *time.Time  `json:"reviewed_at"`
	CreatedAt   time.Time   `json:"created_at"`
}
