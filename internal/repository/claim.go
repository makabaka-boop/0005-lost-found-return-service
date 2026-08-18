package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
)

// ClaimRepository 管理认领持久化。
type ClaimRepository struct {
	q Q
}

func NewClaimRepository(q Q) *ClaimRepository {
	return &ClaimRepository{q: q}
}

// CreateTx 在事务内创建认领申请。
func (r *ClaimRepository) CreateTx(ctx context.Context, tx pgx.Tx, c *model.Claim) (*model.Claim, error) {
	return r.createOn(ctx, tx, c)
}

func (r *ClaimRepository) createOn(ctx context.Context, q Q, c *model.Claim) (*model.Claim, error) {
	out := &model.Claim{}
	err := q.QueryRow(ctx,
		`INSERT INTO claims (item_id, claimant_id, description, proof, status)
		 VALUES ($1,$2,$3,$4,$5)
		 RETURNING id, item_id, claimant_id, description, proof, status, reviewed_by, reviewed_at, created_at`,
		c.ItemID, c.ClaimantID, c.Description, c.Proof, c.Status).
		Scan(&out.ID, &out.ItemID, &out.ClaimantID, &out.Description, &out.Proof, &out.Status,
			&out.ReviewedBy, &out.ReviewedAt, &out.CreatedAt)
	return out, err
}

// GetByID 按 ID 查询。
func (r *ClaimRepository) GetByID(ctx context.Context, id int64) (*model.Claim, bool, error) {
	c := &model.Claim{}
	err := r.q.QueryRow(ctx,
		`SELECT id, item_id, claimant_id, description, proof, status, reviewed_by, reviewed_at, created_at
		 FROM claims WHERE id = $1`, id).
		Scan(&c.ID, &c.ItemID, &c.ClaimantID, &c.Description, &c.Proof, &c.Status,
			&c.ReviewedBy, &c.ReviewedAt, &c.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return c, true, nil
}

// UpdateStatusTx 在事务内更新认领状态。
func (r *ClaimRepository) UpdateStatusTx(ctx context.Context, tx pgx.Tx, id int64, status model.ClaimStatus, reviewer int64) (*model.Claim, error) {
	now := time.Now()
	c := &model.Claim{}
	err := tx.QueryRow(ctx,
		`UPDATE claims SET status = $2, reviewed_by = $3, reviewed_at = $4 WHERE id = $1
		 RETURNING id, item_id, claimant_id, description, proof, status, reviewed_by, reviewed_at, created_at`,
		id, status, reviewer, now).
		Scan(&c.ID, &c.ItemID, &c.ClaimantID, &c.Description, &c.Proof, &c.Status,
			&c.ReviewedBy, &c.ReviewedAt, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}
