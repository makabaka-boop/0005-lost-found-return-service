package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lostfound/internal/model"
)

// UserRepository 管理用户持久化。
type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// GetOrCreate 返回指定 ID 的用户；不存在则按角色创建。
func (r *UserRepository) GetOrCreate(ctx context.Context, id int64, role model.Role) (*model.User, error) {
	u := &model.User{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, phone, email, role, created_at, updated_at FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Phone, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == nil {
		return u, nil
	}
	if err != pgx.ErrNoRows {
		return nil, err
	}
	u, err = r.insert(ctx, id, role)
	return u, err
}

func (r *UserRepository) insert(ctx context.Context, id int64, role model.Role) (*model.User, error) {
	u := &model.User{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (id, role) VALUES ($1, $2)
		 RETURNING id, phone, email, role, created_at, updated_at`, id, role).
		Scan(&u.ID, &u.Phone, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}
